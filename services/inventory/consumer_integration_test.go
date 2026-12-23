//go:build integration

package main

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

type RetryHandler struct {
	attempts int
	t        *testing.T
	cfg      Config
}

func (h *RetryHandler) Handle(
	ctx context.Context,
	event StockAddRequested,
) error {
	h.attempts++

	offset := getCommittedOffset(h.t, h.cfg)

	if offset != -1 {
		h.t.Errorf(
			"premature commit: attempt=%d, offset=%d",
			h.attempts,
			offset,
		)
	}

	if h.attempts < 3 {
		return errors.New("simulated temporary error")
	}

	return nil
}

func TestConsumeRetry(t *testing.T) {
	broker := "localhost:9092"
	topic := createTestTopic(t, broker)

	event := StockAddRequested{
		EventID:     uuid.NewString(),
		ProductName: "Яблоки",
		Quantity:    10,
		RequestedAt: time.Now().UTC(),
	}

	publishTestEvent(t, broker, topic, event)

	cfg := Config{
		KafkaBroker:  broker,
		KafkaTopic:   topic,
		KafkaGroupID: "inventory-v6-retry-" + uuid.NewString(),
	}

	reader := NewConsumer(cfg)
	defer reader.Close()

	handler := &RetryHandler{
		t:   t,
		cfg: cfg,
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		20*time.Second,
	)
	defer cancel()

	err := Consume(ctx, reader, handler)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}

	if handler.attempts != 3 {
		t.Errorf("expected 4 attempts, got %d", handler.attempts)
	}

	offset := getCommittedOffset(t, cfg)

	if offset != 1 {
		t.Errorf("expected committed offset 1, got %d", offset)
	}
}

func createTestTopic(t *testing.T, broker string) string {
	t.Helper()

	topic := "inventory-test-" + uuid.NewString()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	conn, err := kafka.DialContext(ctx, "tcp", broker)
	if err != nil {
		t.Fatalf("connect to Kafka: %v", err)
	}

	defer conn.Close()

	err = conn.SetDeadline(time.Now().Add(10 * time.Second))
	if err != nil {
		t.Fatalf("set deadline: %v", err)
	}

	err = conn.CreateTopics(kafka.TopicConfig{
		Topic:             topic,
		NumPartitions:     1,
		ReplicationFactor: 1,
	})

	if err != nil {
		t.Fatalf("create test topic: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		conn, err := kafka.DialContext(ctx, "tcp", broker)
		if err != nil {
			t.Errorf("cleanup connect to Kafka: %v", err)
			return
		}

		defer conn.Close()

		err = conn.SetDeadline(time.Now().Add(10 * time.Second))
		if err != nil {
			t.Errorf("cleanup set deadline: %v", err)
			return
		}

		err = conn.DeleteTopics(topic)
		if err != nil {
			t.Errorf("delete test topic: %v", err)
		}
	})
	readyCtx, readyCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer readyCancel()

	leader, err := kafka.DialLeader(
		readyCtx,
		"tcp",
		broker,
		topic,
		0,
	)
	if err != nil {
		t.Fatalf("wait for test topic readiness: %v", err)
	}
	leader.Close()
	return topic
}

func publishTestEvent(
	t *testing.T,
	broker string,
	topic string,
	event StockAddRequested,
) {
	t.Helper()

	body, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal test event: %v", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	conn, err := kafka.DialLeader(
		ctx, "tcp", broker, topic, 0,
	)
	if err != nil {
		t.Fatalf("connect to partition leader: %v", err)
	}
	defer conn.Close()

	err = conn.SetDeadline(time.Now().Add(10 * time.Second))
	if err != nil {
		t.Fatalf("set deadline: %v", err)
	}

	_, err = conn.WriteMessages(kafka.Message{
		Key:   []byte(event.ProductName),
		Value: body,
	})
	if err != nil {
		t.Fatalf("publish test event: %v", err)
	}
}

func getCommittedOffset(t *testing.T, cfg Config) int64 {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	client := &kafka.Client{
		Addr: kafka.TCP(cfg.KafkaBroker),
	}

	resp, err := client.OffsetFetch(ctx, &kafka.OffsetFetchRequest{
		GroupID: cfg.KafkaGroupID,
		Topics: map[string][]int{
			cfg.KafkaTopic: {0},
		},
	})
	if err != nil {
		t.Fatalf("fetch offset: %v", err)
	}

	if resp.Error != nil {
		t.Fatalf("offset response: %v", resp.Error)
	}

	partitions := resp.Topics[cfg.KafkaTopic]

	if len(partitions) != 1 {
		t.Fatalf("expected one partition, got %d", len(partitions))
	}

	if partitions[0].Error != nil {
		t.Fatalf("partition error: %v", partitions[0].Error)
	}

	return partitions[0].CommittedOffset
}

type FailingHandler struct {
	attempts int
	started  chan struct{}
}

func (h *FailingHandler) Handle(
	ctx context.Context,
	event StockAddRequested,
) error {
	h.attempts++

	if h.attempts == 1 {
		close(h.started)
	}

	return errors.New("simulated persistent error")
}

func TestConsumeCancelDuringRetry(t *testing.T) {
	broker := "localhost:9092"
	topic := createTestTopic(t, broker)

	event := StockAddRequested{
		EventID:     uuid.NewString(),
		ProductName: "Яблоки",
		Quantity:    10,
		RequestedAt: time.Now().UTC(),
	}

	publishTestEvent(t, broker, topic, event)

	cfg := Config{
		KafkaBroker:  broker,
		KafkaTopic:   topic,
		KafkaGroupID: "inventory-v6-cancel-" + uuid.NewString(),
	}

	reader := NewConsumer(cfg)
	defer reader.Close()

	handler := &FailingHandler{
		started: make(chan struct{}),
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		20*time.Second,
	)
	defer cancel()

	go func() {
		select {
		case <-handler.started:
			time.Sleep(100 * time.Millisecond)
			cancel()
		case <-ctx.Done():
			return
		}
	}()

	err := Consume(ctx, reader, handler)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled, got %v", err)
	}

	if handler.attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", handler.attempts)
	}

	offset := getCommittedOffset(t, cfg)

	if offset != -1 {
		t.Errorf("expected offset -1, got %d", offset)
	}
}
