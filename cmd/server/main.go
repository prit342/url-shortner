package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/prit342/url-shortner/internal/app"
	"github.com/prit342/url-shortner/internal/config"
	"github.com/prit342/url-shortner/internal/service"
	"github.com/prit342/url-shortner/internal/store"
	_ "github.com/prit342/url-shortner/internal/transport/httpapi"
	ht "github.com/prit342/url-shortner/internal/transport/httpapi"
)

const (
	dbPingTimeout = 15 * time.Second
)

// connectToDatabase initialises a new database connection using the provided DSN and waits till maxWaitTimeForReady
func connectToDatabase(ctx context.Context, driver, dsn string, maxWaitTimeForReady time.Duration) (*sql.DB, error) {
	ctx, cancel := context.WithTimeout(ctx, maxWaitTimeForReady)
	defer cancel()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	// Retry loop with ticker
	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("database connection timeout: %w", ctx.Err())
		case <-ticker.C:

			db, err := sql.Open(driver, dsn)
			if err != nil {
				log.Printf("Failed to open database connection: %v", err)
				continue
			}

			if err := db.PingContext(ctx); err != nil {
				log.Printf("Failed to ping database: %v", err)
				db.Close()
				continue
			}

			log.Println("Database connection established successfully")

			return db, nil
		}
	}
}

func main() {

	cfg, err := config.ParseConfiguration()
	if err != nil {
		log.Fatal("failed to parse configuration:", err)
	}

	ctx, cancelFunc := context.WithCancel(context.Background())
	defer cancelFunc()
	dbConn, err := connectToDatabase(ctx, "mysql", cfg.DataSrcName, dbPingTimeout)
	if err != nil {
		log.Fatalf("failed to connect to the database: %v", err)
	}
	defer func() {
		if err := dbConn.Close(); err != nil {
			log.Fatalf("failed to close database connection: %v", err)
		}
	}()

	store, err := store.New(dbConn)
	if err != nil {
		log.Fatalf("failed initialise DB store: %v", err)
	}

	// initialise the URL service
	urlService, err := service.NewURLService(store)
	if err != nil {
		log.Fatal("failed to initialise the URL service")
	}

	app, err := app.New(urlService, cfg)
	if err != nil {
		log.Fatalf("failed to create a new instance of application: %v", err)
	}

	httpServer, err := ht.New(app)
	if err != nil {
		log.Fatalf("failed to create new HTTP server: %v", err)
	}

	if err := httpServer.Run(ctx); err != nil {
		log.Fatalf("failed to run HTTP server: %v", err)
	}

}
