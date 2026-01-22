package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labring/lang-detector-service/internal/database"
	"github.com/labring/lang-detector-service/pkg/api"
	"github.com/labring/lang-detector-service/pkg/service"
)

var (
	port    = flag.String("port", "8080", "server port")
	version = "1.0.0"

	// Database flags
	dbDSN = flag.String("db-dsn", database.DefaultConfig().DSN, "database DSN")
)

func main() {
	flag.Parse()

	if envPort := os.Getenv("PORT"); envPort != "" {
		*port = envPort
	}

	// Override database config from environment variables
	if env := os.Getenv("DB_DSN"); env != "" {
		*dbDSN = env
	}

	var dbCache *database.Cache

	if *dbDSN == "" {
		log.Println("No DB DSN provided; running without persistence")
	} else {
		dbConfig := &database.Config{
			DSN:             *dbDSN,
			MaxOpenConns:    25,
			MaxIdleConns:    5,
			ConnMaxLifetime: 5 * time.Minute,
		}

		db, err := database.Connect(dbConfig)
		if err != nil {
			log.Printf("Warning: failed to connect to database (running without persistence): %v", err)
		} else {
			log.Printf("Connected to database")

			if err := database.InitSchema(db); err != nil {
				log.Printf("Warning: failed to initialize schema (running without persistence): %v", err)
			} else {
				log.Printf("Database schema initialized successfully")
				dbCache = database.NewCache(db)
			}

			defer func() {
				if err := database.Close(db); err != nil {
					log.Printf("Error closing database: %v", err)
				}
			}()
		}
	}

	detectorService := service.NewDetectorService(dbCache)
	handler := api.NewHandler(detectorService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/detect", handler.DetectLanguagePOST)
	mux.HandleFunc("GET /api/v1/detect", handler.DetectLanguageGET)
	mux.HandleFunc("GET /api/v1/languages", handler.GetLanguages)
	addr := fmt.Sprintf(":%s", *port)
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	// Listen for termination signals to shut down gracefully
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-stop
		log.Printf("Received signal %s, shutting down...", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Graceful shutdown failed: %v", err)
		}
	}()

	log.Printf("Starting Lang Detector Service v%s on %s\n", version, addr)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v\n", err)
	}
}
