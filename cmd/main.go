package main

import (
	"context"
	db "em-subscriptions/database"
	"em-subscriptions/internal/handlers"
	"em-subscriptions/migrator"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

const (
	timeout     = 20
	defaultPort = "8080"
)

func mustSetEnv() error {
	err := godotenv.Load()
	if err != nil {
		return err
	}
	return nil
}

func main() {
	fmt.Println("Starting app Subscriptions")
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := mustSetEnv(); err != nil {
		panic(err)
	}

	slog.SetDefault(logger)

	err := db.ConnectDB()
	if err != nil {
		log.Panic(err)
	}
	defer db.Close()

	migrator.RunMigrations()

	mux := http.NewServeMux()
	mux.HandleFunc("/subscription", handlers.HandleSubscription)
	mux.HandleFunc("/amount", handlers.Amount)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = defaultPort
	}
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: mux,
	}

	go func() {
		log.Println("starting server")
		err = srv.ListenAndServe()
		if err != nil {
			log.Println(err.Error())
			return
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*timeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Println("server aborted")
	}
}
