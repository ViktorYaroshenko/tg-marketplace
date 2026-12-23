package main

import (
	"errors"
	"os"
)

type Config struct {
	DatabaseURL  string
	KafkaBroker  string
	KafkaTopic   string
	KafkaGroupID string
}

func LoadConfig() (Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is empty")
	}

	kafkaBroker := os.Getenv("KAFKA_BROKER")

	if kafkaBroker == "" {
		return Config{}, errors.New("KAFKA_BROKER is empty")
	}

	kafkaTopic := os.Getenv("KAFKA_TOPIC")

	if kafkaTopic == "" {
		return Config{}, errors.New("KAFKA_TOPIC is empty")
	}

	kafkaGroupID := os.Getenv("KAFKA_GROUP_ID")

	if kafkaGroupID == "" {
		return Config{}, errors.New("KAFKA_GROUP_ID is empty")
	}

	return Config{
		DatabaseURL:  databaseURL,
		KafkaBroker:  kafkaBroker,
		KafkaTopic:   kafkaTopic,
		KafkaGroupID: kafkaGroupID,
	}, nil
}
