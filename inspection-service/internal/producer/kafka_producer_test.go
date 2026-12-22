package producer

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

type outboxStub struct {
	id               int64
	readErr, markErr error
	marked           []int64
	notify           chan struct{}
}

func (s *outboxStub) NextPending(ctx context.Context) (int64, error) {
	if s.notify != nil {
		select {
		case s.notify <- struct{}{}:
		default:
		}
	}
	return s.id, s.readErr
}
func (s *outboxStub) MarkPublished(ctx context.Context, id int64) error {
	s.marked = append(s.marked, id)
	return s.markErr
}

type writerStub struct {
	records []*kgo.Record
	err     error
	closed  bool
}

func (s *writerStub) ProduceSync(ctx context.Context, records ...*kgo.Record) kgo.ProduceResults {
	s.records = append(s.records, records...)
	results := make(kgo.ProduceResults, 0, len(records))
	for _, record := range records {
		results = append(results, kgo.ProduceResult{Record: record, Err: s.err})
	}
	return results
}
func (s *writerStub) Close() { s.closed = true }

func TestPublishPending(t *testing.T) {
	failure := errors.New("operation failed")
	for _, tc := range []struct {
		name                                string
		readErr, writeErr, markErr, wantErr error
		wantRecords, wantMarked             int
	}{
		{"no event", sql.ErrNoRows, nil, nil, nil, 0, 0},
		{"outbox unavailable", failure, nil, nil, failure, 0, 0},
		{"Kafka unavailable", nil, failure, nil, failure, 1, 0},
		{"mark failure", nil, nil, failure, failure, 1, 1},
		{"success", nil, nil, nil, nil, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &outboxStub{id: 12, readErr: tc.readErr, markErr: tc.markErr}
			writer := &writerStub{err: tc.writeErr}
			p := &KafkaProducer{client: writer, repo: repo, topic: "inspection.completed"}
			err := p.publishPending(context.Background())
			if !errors.Is(err, tc.wantErr) || len(writer.records) != tc.wantRecords || len(repo.marked) != tc.wantMarked {
				t.Fatalf("error=%v, records=%d, marked=%v", err, len(writer.records), repo.marked)
			}
			if len(writer.records) > 0 {
				r := writer.records[0]
				if r.Topic != "inspection.completed" || string(r.Key) != "12" || string(r.Value) != `{"inspection_id":12}` {
					t.Fatalf("record=%+v", r)
				}
			}
			if len(repo.marked) > 0 && repo.marked[0] != 12 {
				t.Fatalf("marked=%v", repo.marked)
			}
			p.Close()
			if !writer.closed {
				t.Fatal("writer not closed")
			}
		})
	}
}

func TestNewKafkaProducer(t *testing.T) {
	p, err := NewKafkaProducer("127.0.0.1:1", "inspection.completed", &outboxStub{})
	if err != nil {
		t.Fatal(err)
	}
	if p.topic != "inspection.completed" || p.client == nil {
		t.Fatal("producer not configured")
	}
	p.Close()
}

func TestProducerRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	repo := &outboxStub{readErr: errors.New("temporary failure"), notify: make(chan struct{}, 1)}
	p := &KafkaProducer{client: &writerStub{}, repo: repo, topic: "inspection.completed"}
	done := make(chan struct{})
	go func() { p.Run(ctx); close(done) }()
	select {
	case <-repo.notify:
		cancel()
	case <-time.After(5 * time.Second):
		t.Fatal("producer did not check outbox")
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("producer did not stop after cancellation")
	}
}
