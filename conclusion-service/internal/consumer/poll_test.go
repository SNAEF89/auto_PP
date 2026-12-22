package consumer

import (
	"context"
	"errors"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"
)

type pollStub struct {
	record             *kgo.Record
	pollErr, commitErr error
	polls, rebalances  int
	committed          []*kgo.Record
}

func (s *pollStub) PollRecords(ctx context.Context, max int) kgo.Fetches {
	s.polls++
	partition := kgo.FetchPartition{Partition: 0}
	if s.polls == 1 && s.record != nil {
		partition.Records = []*kgo.Record{s.record}
	} else {
		partition.Err = s.pollErr
	}
	return kgo.Fetches{{Topics: []kgo.FetchTopic{{Topic: "inspection.completed", Partitions: []kgo.FetchPartition{partition}}}}}
}
func (s *pollStub) CommitRecords(ctx context.Context, records ...*kgo.Record) error {
	s.committed = append(s.committed, records...)
	return s.commitErr
}
func (s *pollStub) AllowRebalance() { s.rebalances++ }

func TestConsumeRecords(t *testing.T) {
	failure := errors.New("generation failed")
	commitFailure := errors.New("commit failed")
	pollingDone := context.Canceled
	for _, tc := range []struct {
		name, value                    string
		serviceErr, commitErr, wantErr error
		calls, commits, rebalances     int
	}{
		{"success", `{"inspection_id":12}`, nil, nil, pollingDone, 1, 1, 1},
		{"invalid event discarded", `{}`, nil, nil, pollingDone, 0, 1, 1},
		{"generation fails without commit", `{"inspection_id":12}`, failure, nil, failure, 1, 0, 0},
		{"commit failure returned", `{"inspection_id":12}`, nil, commitFailure, commitFailure, 1, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			record := &kgo.Record{Topic: "inspection.completed", Value: []byte(tc.value), Offset: 3}
			client := &pollStub{record: record, pollErr: pollingDone, commitErr: tc.commitErr}
			gen := &generatorStub{err: tc.serviceErr}
			err := consumeRecords(context.Background(), client, gen)
			if !errors.Is(err, tc.wantErr) || gen.calls != tc.calls || len(client.committed) != tc.commits || client.rebalances != tc.rebalances {
				t.Fatalf("error=%v, calls=%d, commits=%d, rebalances=%d", err, gen.calls, len(client.committed), client.rebalances)
			}
			if len(client.committed) > 0 && client.committed[0] != record {
				t.Fatal("committed wrong record")
			}
		})
	}
}

func TestConsumerCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	RunKafkaConsumer(ctx, "127.0.0.1:1", "inspection.completed", "test-group", &generatorStub{})
	err := consumeMessages(ctx, "127.0.0.1:1", "inspection.completed", "test-group", &generatorStub{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v", err)
	}
}
