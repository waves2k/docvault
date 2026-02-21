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

	"github.com/jackc/pgx/v5"
	"github.com/waves2k/docvault/internal/config"
	"github.com/waves2k/docvault/internal/handler/auth_handler"
	"github.com/waves2k/docvault/internal/repository"
	"github.com/waves2k/docvault/internal/service"
)

func main() {

	// getting config

	conf := config.Load()
	// configing database

	conn, err := pgx.Connect(context.Background(), conf.DSN())
	if err != nil {
		panic(err)
	}

	// configuring repositories
	userRepo := repository.NewUserRepo(conn)

	// configuring services
	authService := service.NewAuthService(userRepo, conf.JWTSecret)

	// configing endpoints, setup router
	router := http.NewServeMux()

	router.HandleFunc("GET /test", func(w http.ResponseWriter, r *http.Request) {
		bytes, err := json.Marshal("Hello world")
		if err != nil {
			panic(err)
		}
		w.Write(bytes)
	})

	router.HandleFunc("POST /register", auth_handler.Register(authService))
	router.HandleFunc("POST /login", auth_handler.Login(authService))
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
