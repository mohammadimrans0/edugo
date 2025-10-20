package main

import (
	"fmt"
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mohammadimrans0/edugo/internal/config"
	// "github.com/mohammadimrans0/edugo/internal/http/handlers/student"
	// "github.com/mohammadimrans0/edugo/internal/storage/sqlite"
)

func main() {
	// load config
	cfg := config.MustLoad()

	// database setup
	// storage, err := sqlite.New(cfg)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// slog.Info("storage initialized", slog.String("env", cfg.Env), slog.String("version", "1.0.0"))

	// setup router
	router := http.NewServeMux()

	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "🚀 Server is running successfully!")
	})

	// router.HandleFunc("POST /api/students", student.New(storage))
	// router.HandleFunc("GET /api/students/{id}", student.GetById(storage))
	// router.HandleFunc("GET /api/students", student.GetList(storage))

	// setup server
	server := http.Server{
		Addr:    cfg.HttpServer.Host,
		Handler: router,
	}

	slog.Info("server started", slog.String("host", cfg.HttpServer.Host))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("failed to start server")
		}
	}()

	<-done

	slog.Info("shutting down the server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("server shutdown successfully")

}
