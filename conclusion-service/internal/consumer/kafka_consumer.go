package consumer

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"auto_PP/conclusion-service/internal/events"
	"auto_PP/conclusion-service/internal/models"

	"github.com/twmb/franz-go/pkg/kgo"
)

type ConclusionGenerator interface {
	GenerateByID(ctx context.Context, id int64) (models.Conclusion, error)
}

func RunKafkaConsumer(
	ctx context.Context,
	broker string,
	topic string,
	groupID string,
	service ConclusionGenerator,
) {
	log.Println("Kafka consumer started")

	for ctx.Err() == nil {
		err := consumeMessages(
			ctx, broker, topic, groupID, service,
		)

		if ctx.Err() != nil {
			return
		}

		if err != nil {
			log.Printf("Kafka consumer error: %v", err)
		}

		select {
		case <-ctx.Done():
			return

		case <-time.After(2 * time.Second):
		}
	}
}

func consumeMessages(
	ctx context.Context,
	broker string,
	topic string,
	groupID string,
	service ConclusionGenerator,
) error {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(broker),
		kgo.ConsumeTopics(topic),
		kgo.ConsumerGroup(groupID),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
	)

	if err != nil {
		return err
	}

	defer client.CloseAllowingRebalance()
	return consumeRecords(ctx, client, service)
}

type recordConsumer interface {
	PollRecords(context.Context, int) kgo.Fetches
	CommitRecords(context.Context, ...*kgo.Record) error
	AllowRebalance()
}

func consumeRecords(ctx context.Context, client recordConsumer, service ConclusionGenerator) error {
	for {
		fetches := client.PollRecords(ctx, 1)

		if err := fetches.Err(); err != nil {
			return err
		}

		for _, record := range fetches.Records() {
			taskCtx, cancel := context.WithTimeout(
				ctx, 15*time.Second,
			)

			err := processEvent(taskCtx, record.Value, service)

			if err == nil {
				err = client.CommitRecords(taskCtx, record)
			}

			cancel()

			if err != nil {
				return err
			}
		}

		client.AllowRebalance()
	}
}

func processEvent(
	ctx context.Context,
	data []byte,
	service ConclusionGenerator,
) error {
	var event events.InspectionCompleted

	err := json.Unmarshal(data, &event)

	if err != nil || event.InspectionID <= 0 {
		log.Printf("Kafka: invalid event: %q", data)
		return nil
	}

	log.Printf(
		"Kafka: inspection %d received",
		event.InspectionID,
	)

	item, err := service.GenerateByID(
		ctx,
		event.InspectionID,
	)

	if err != nil {
		return err
	}

	log.Printf(
		"Kafka: conclusion %d saved for inspection %d",
		item.ID,
		item.InspectionID,
	)

	return nil
}
