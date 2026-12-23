package main

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type StockAddRequested struct {
	EventID     string    `json:"event_id"`
	ProductName string    `json:"product_name"`
	Quantity    int       `json:"quantity"`
	RequestedAt time.Time `json:"requested_at"`
}

func DecodeEvent(data []byte) (StockAddRequested, error) {
	var res StockAddRequested
	err := json.Unmarshal(data, &res)
	if err != nil {
		return StockAddRequested{}, err
	}
	return res, nil
}

func ValidateEvent(event StockAddRequested) error {
	if strings.TrimSpace(event.ProductName) == "" {
		return errors.New("product_name is empty")
	}
	if event.Quantity <= 0 {
		return errors.New("quantity must be positive")
	}
	_, err := uuid.Parse(event.EventID)
	if err != nil {
		return errors.New("event_id must be a valid UUID")
	}
	if event.RequestedAt.IsZero() {
		return errors.New("requested_at must not be zero")
	}
	return nil
}
