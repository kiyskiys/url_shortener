package main

import (
	"log/slog"
	"net/http"
	"os"
	"url_shortener/internal/config"
	"url_shortener/internal/http_server/handlers/delete"
	"url_shortener/internal/http_server/handlers/redirect"
	"url_shortener/internal/http_server/handlers/url/save"
	"url_shortener/internal/http_server/middleware/logger"
	sl "url_shortener/internal/lib/logger"
	"url_shortener/internal/storage/sqlite"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	conf := config.MustLoad()

	log := setupLogger(conf.Env)

	log.Info("Starting url-shortener", slog.String("env", conf.Env))

	storage, err := sqlite.New(conf.StoragePath)
	if err != nil {
		log.Error("failed to init storage", sl.Err(err))
		os.Exit(1)
	}

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(logger.New(log))
	router.Use(middleware.Recoverer) //помогает от паники
	router.Use(middleware.URLFormat)

	router.Route("/url", func(r chi.Router) {
		r.Use(middleware.BasicAuth("url_shortener", map[string]string{
			conf.HttpServer.User: conf.HttpServer.Password,
		})) //TODO: add more than one user

		r.Post("/", save.New(log, storage))

		r.Delete("/{alias}", delete.New(log, storage))
	})

	router.Get("/{alias}", redirect.New(log, storage))

	log.Info("starting server", slog.String("address", conf.Address))

	serv := &http.Server{
		Addr:         conf.Address,
		Handler:      router,
		ReadTimeout:  conf.HttpServer.Timeout,
		WriteTimeout: conf.HttpServer.Timeout,
		IdleTimeout:  conf.HttpServer.IdleTimeout,
	}
	if err := serv.ListenAndServe(); err != nil {
		log.Error("failer to start a server")
	}

	log.Error("server stopped")
	// TODO: run server
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger
	switch env {
	case envLocal:
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envDev:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}

	return log
}
