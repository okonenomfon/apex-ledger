package main

import (
	"context"
	"log"

	"github.com/okonenomfon/apex-ledger/internal/api"
	"github.com/okonenomfon/apex-ledger/internal/db"
)

func main() {
	// Connect DB
	ctx := context.Background()
	connPool, err := db.Connect(ctx)
	if err != nil {
		log.Fatalf("cannot connect to db: %v", err)
	}
	defer connPool.Close()

	// Initialize Store
	store := db.NewStore(connPool)

	// Start API Server
	server := api.NewServer(store)
	serverAddress := "0.0.0.0:8080"

	log.Printf("Server starting on %s", serverAddress)
	err = server.Start(serverAddress)
	if err != nil {
		log.Fatalf("cannot start server: %v", err)
	}
}