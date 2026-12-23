package main

import (
	"context"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

func NewConsumer(cfg Config) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{cfg.KafkaBroker},
		Topic:          cfg.KafkaTopic,
		GroupID:        cfg.KafkaGroupID,
		CommitInterval: 0,
		StartOffset:    kafka.FirstOffset,
	})
}

func Consume(ctx context.Context, reader *kafka.Reader, handler EventHandler) error {
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			return err
		}

		event, err := DecodeEvent(msg.Value)
		if err != nil {
			log.Printf("Event decode failed: error=%v partition=%d offset=%d",
				err,
				msg.Partition,
				msg.Offset,
			)
			err = reader.CommitMessages(ctx, msg)
			if err != nil {
				return err
			}
			continue
		}

		err = ValidateEvent(event)
		if err != nil {
			log.Printf("Event validation failed: error=%v partition=%d offset=%d",
				err,
				msg.Partition,
				msg.Offset,
			)
			err = reader.CommitMessages(ctx, msg)
			if err != nil {
				return err
			}
			continue
		}

		for {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			err = handler.Handle(ctx, event)

			if err == nil {
				break
			}

			log.Printf("Handler failed: event_id=%s error=%v", event.EventID, err)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(3 * time.Second):
			}
		}

		err = reader.CommitMessages(ctx, msg)
		if err != nil {
			return err
		}

		log.Printf(
			"Event committed: partition=%d offset=%d",
			msg.Partition,
			msg.Offset,
		)
	}
}
