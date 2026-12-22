package producer

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"strconv"
	"time"

	"auto_PP/inspection-service/internal/events"

	"github.com/twmb/franz-go/pkg/kgo"
)

type OutboxRepository interface {
	NextPending(ctx context.Context) (int64, error)
	MarkPublished(ctx context.Context, id int64) error
}

type kafkaWriter interface {
	ProduceSync(context.Context, ...*kgo.Record) kgo.ProduceResults
	Close()
}

type KafkaProducer struct {
	client kafkaWriter
	repo   OutboxRepository
	topic  string
}

func NewKafkaProducer(
	broker string,
	topic string,
	repo OutboxRepository,
) (*KafkaProducer, error) {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(broker),
		kgo.RequiredAcks(kgo.AllISRAcks()),
		kgo.RecordDeliveryTimeout(10*time.Second),
	)

	if err != nil {
		return nil, err
	}

	return &KafkaProducer{
		client: client,
		repo:   repo,
		topic:  topic,
	}, nil
}

func (p *KafkaProducer) Close() {
	p.client.Close()
}

func (p *KafkaProducer) Run(ctx context.Context) {
	log.Println("Kafka producer started")

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			taskCtx, cancel := context.WithTimeout(
				ctx, 15*time.Second,
			)

			err := p.publishPending(taskCtx)
			cancel()

			if err != nil {
				log.Printf("Kafka publish error: %v", err)
			}
		}
	}
}

func (p *KafkaProducer) publishPending(
	ctx context.Context,
) error {
	id, err := p.repo.NextPending(ctx)

	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	event := events.InspectionCompleted{
		InspectionID: id,
	}

	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	record := &kgo.Record{
		Topic: p.topic,
		Key:   []byte(strconv.FormatInt(id, 10)),
		Value: data,
	}

	err = p.client.ProduceSync(ctx, record).FirstErr()
	if err != nil {
		return err
	}

	if err := p.repo.MarkPublished(ctx, id); err != nil {
		return err
	}

	log.Printf("Kafka: inspection %d published", id)

	return nil
}
