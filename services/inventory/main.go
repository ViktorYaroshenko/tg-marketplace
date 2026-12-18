package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		log.Fatal(err)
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
		log.Fatal(err)
	}

	defer pooldb.Close()

	log.Print("Successfully connected to PostgreSQL")

	<-ctx.Done()
	log.Print("Inventory service shutting down")
}
