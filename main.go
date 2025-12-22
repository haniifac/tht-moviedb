package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/haniifac/moviesdiscovery/api"
	db "github.com/haniifac/moviesdiscovery/db/store"
	"github.com/haniifac/moviesdiscovery/util"
)

func main() {
	config, err := util.LoadConfig(".")
	if err != nil {
		log.Fatal("cannot load config: ", err)
	}

	conn, err := sql.Open(config.DBDriver, config.DBSource)
	if err != nil {
		log.Fatal("cannot connect to db: ", err)
	}

	store := db.NewStore(conn)

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start background DB health checker
	startDBHealthChecker(ctx, store, config)

	server := runGinServer(config, store)

	// Channel to listen for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Wait for interrupt signal
	<-quit
	log.Println("Shutting down server...")

	// Cancel context to stop background goroutines
	cancel()

	// Give outstanding requests 30 seconds to complete
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	// Close database connection
	if err := conn.Close(); err != nil {
		log.Printf("Error closing database connection: %v", err)
	}

	log.Println("Server exited")
}

func runGinServer(config util.Config, store db.Store) *api.Server {
	server, err := api.NewServer(config, store)
	if err != nil {
		log.Fatal("cannot create server: ", err)
	}

	go func() {
		err = server.Start(config.HTTPServerAddress)
		if err != nil {
			log.Printf("Server error: %v", err)
		}
	}()

	return server
}


func startDBHealthChecker(ctx context.Context, store db.Store, config util.Config) {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				log.Println("Stopping database health checker")
				return
			case <-ticker.C:
				if err := store.Ping(); err != nil {
					log.Printf("Database connection lost, attempting to reconnect: %v", err)
					// Try to reconnect
					newConn, err := sql.Open(config.DBDriver, config.DBSource)
					if err != nil {
						log.Printf("Failed to open new DB connection: %v", err)
						continue
					}
					if err := newConn.Ping(); err != nil {
						log.Printf("Failed to ping new DB connection: %v", err)
						newConn.Close()
						continue
					}
					// Successfully reconnected
					log.Println("Database reconnected successfully")
				}
			}
		}
	}()
}