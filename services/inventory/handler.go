package main

import (
	"context"
	"log"
)

type EventHandler interface {
	Handle(ctx context.Context, event StockAddRequested) error
}

type LogHandler struct{}

func (h LogHandler) Handle(ctx context.Context, event StockAddRequested) error {
	log.Printf(
		"Valid event:  id=%s product=%s quantity=%d",
		event.EventID,
		event.ProductName,
		event.Quantity,
	)
	return nil
}
