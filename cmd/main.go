package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"note-service/internal/config"
	"note-service/internal/handler/auth"
	"note-service/internal/handler/note"
	"note-service/internal/handler/user"
	"note-service/internal/middleware"
	"note-service/internal/service"
	"note-service/internal/storage/postgres"
	"note-service/pkg/logger"
	"note-service/pkg/logger/sl"

	"os"
)

func main() {
	cfg := config.MustLoad()

	log := logger.SetupLogger(cfg.ENV)

	log.Debug("starting note-service", slog.String("env", cfg.ENV))
	log.Debug("Configuration loaded")

	storage, err := postgres.New(cfg.DB)
	if err != nil {
		log.Error("failed to init storage", sl.Err(err))
		os.Exit(1)
	}

	log.Debug("initializing database")

	userService := service.NewUserService(
		postgres.NewUserStorage(storage),
	)
	noteService := service.NewNoteService(
		postgres.NewNoteStorage(storage),
	)
	authService := service.NewAuthService(cfg.Jwt)

	log.Debug("initializing services")

	noteHandler := note.NewHandler(noteService)
	userHandler := user.NewHandler(userService)
	authHandler := auth.NewHandler(userService, authService)

	log.Debug("initializing handlers")

	authMiddleware := middleware.Auth(authService)

	log.Debug("Setting up logger")

	logMiddleware := middleware.Logger(log)

	http.Handle(
		"/users/",
		authMiddleware(
			logMiddleware(
				http.HandlerFunc(noteHandler.ServeHTTP),
			),
		),
	)
	http.HandleFunc("/users", userHandler.ServeHTTP)
	http.HandleFunc("/auth/login", authHandler.ServeHTTP)

	log.Debug("starting server")

	if err := http.ListenAndServe(fmt.Sprintf("%s:%d", cfg.Host, cfg.Port), nil); err != nil {
		log.Error("failed to start server", sl.Err(err))
	}

	log.Debug("stopping server")
}
