package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	pooldb, err := NewDB(dbCtx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		return err
	}

	defer pooldb.Close()

	log.Print("Successfully connected to PostgreSQL")
	handler := LogHandler{}
	reader := NewConsumer(cfg)
	defer reader.Close()
	err = Consume(ctx, reader, handler)
	if err != nil && !(ctx.Err() != nil && errors.Is(err, ctx.Err())) {
		return fmt.Errorf("consumer failed: %w", err)
	}
	log.Print("Inventory service shutting down")
	return nil
}
