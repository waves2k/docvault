package main

import (
	"context"
	"encoding/json"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {

	// get config

	// configure database

	// configure endpoints, setup router
	router := http.NewServeMux()

	router.HandleFunc("GET /test", func(w http.ResponseWriter, r *http.Request) {
		bytes, err := json.Marshal("Hello world")
		if err != nil {
			panic(err)
		}
		w.Write(bytes)
	})

	// router.HandleFunc("POST /register", handler.Register())
	// router.HandleFunc("POST /login", handler.Login())
	// router.HandleFunc("POST /documents", handler.CreateDocument())

	// setup server
	server := http.Server{
		Addr:    "localhost:8082",
		Handler: router,
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func(chan<- os.Signal) {
		if err := server.ListenAndServe(); err != nil {
			log.Fatal("Failed during started server.")
		}
	}(done)

	<-done

	slog.Info("Shutting down the server.")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("Server shutted down successfuly.")
}
