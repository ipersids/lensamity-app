package main

import (
	"context"
	"lensamity/internal/auth"
	"lensamity/internal/config"
	"lensamity/internal/db"
	"lensamity/internal/handler"
	"lensamity/internal/middleware"
	"lensamity/internal/storage"
	"lensamity/internal/uploads"
	"lensamity/internal/users"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type handlers struct {
	auth  *handler.AuthHandler
	user  *handler.UserHandler
	photo *handler.PhotoHandler
}

func (h *handlers) registerRoutes(mux *http.ServeMux, authRequiredMiddleware func(http.HandlerFunc) http.HandlerFunc) {
	// 1. Public routes
	mux.HandleFunc("GET /health", handler.HealthCheck)
	mux.HandleFunc("POST /api/auth/signup", handler.Handle(h.auth.Signup))
	mux.HandleFunc("POST /api/auth/login", handler.Handle(h.auth.Login))
	mux.HandleFunc("POST /api/auth/logout", handler.Handle(h.auth.Logout))
	mux.HandleFunc("POST /api/auth/logout-all", authRequiredMiddleware(handler.Handle(h.auth.LogoutAll)))
	mux.HandleFunc("GET /api/auth/session", authRequiredMiddleware(handler.Handle(h.auth.Session)))
	mux.HandleFunc("GET /api/auth/username-availability", handler.Handle(h.auth.UsernameAvailability))

	// 2. Profile and photo viewing (requires login)
	mux.HandleFunc("GET /api/users/{username}", authRequiredMiddleware(handler.Handle(h.user.GetUserProfile)))
	mux.HandleFunc("GET /api/users/{username}/photos", authRequiredMiddleware(handler.Handle(h.user.GetUserPhotos)))
	mux.HandleFunc("GET /api/users/{username}/photos/{id}", authRequiredMiddleware(handler.Handle(h.user.GetUserPhotoByID)))

	// 3. Strict Session Protected routes
	mux.HandleFunc("POST /api/photos/upload", authRequiredMiddleware(handler.Handle(h.photo.UploadIntent)))
	mux.HandleFunc("POST /api/photos/{id}/complete", authRequiredMiddleware(handler.Handle(h.photo.UploadComplete)))
	mux.HandleFunc("DELETE /api/photos/{id}", authRequiredMiddleware(handler.Handle(h.photo.Delete)))

	mux.Handle("DELETE /api/users/me", authRequiredMiddleware(handler.Handle(h.user.DeleteMyProfile)))
	mux.Handle("PUT /api/users/me/profile", authRequiredMiddleware(handler.Handle(h.user.UpdateMyProfile)))
	mux.Handle("PUT /api/users/me/username", authRequiredMiddleware(handler.Handle(h.user.UpdateMyUsername)))
	mux.Handle("PUT /api/users/me/password", authRequiredMiddleware(handler.Handle(h.auth.UpdateMyPassword)))
	mux.Handle("POST /api/users/me/avatar/uploads", authRequiredMiddleware(handler.Handle(h.photo.UploadAvatarIntent)))
	mux.Handle("POST /api/users/me/avatar/uploads/{id}/complete", authRequiredMiddleware(handler.Handle(h.photo.UploadAvatarComplete)))
	mux.Handle("DELETE /api/users/me/avatar", authRequiredMiddleware(handler.Handle(h.photo.DeleteAvatar)))
}

func main() {
	slog.SetDefault(slog.New(middleware.RequestIDLogHandler(slog.NewTextHandler(os.Stderr, nil))))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	conf, err := config.Load()
	if err != nil {
		slog.Error("failed to load environment configuration", "error", err)
		os.Exit(1)
	}

	store, err := db.NewStore(ctx, conf.DatabaseURL)
	if err != nil {
		slog.Error("DB store initialisation failed", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	storage, err := storage.NewS3Client(conf.S3)
	if err != nil {
		slog.Error("S3 storage initialisation failed", "error", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()

	authService, err := auth.NewAuthService(store, conf.SessionSecret, auth.NewPwnedPasswords())
	if err != nil {
		slog.Error("auth service initialisation failed", "error", err)
		os.Exit(1)
	}

	userService, err := users.NewUserService(store, storage)
	if err != nil {
		slog.Error("user service initialisation failed", "error", err)
		os.Exit(1)
	}

	photoService, err := uploads.NewPhotoService(store, storage)
	if err != nil {
		slog.Error("photo service initialisation failed", "error", err)
		os.Exit(1)
	}

	authHandler, err := handler.NewAuthHandler(authService)
	if err != nil {
		slog.Error("auth handler initialisation failed", "error", err)
		os.Exit(1)
	}

	userHandler, err := handler.NewUserHandler(userService)
	if err != nil {
		slog.Error("user handler initialisation failed", "error", err)
		os.Exit(1)
	}

	photoHandler, err := handler.NewPhotoHandler(photoService)
	if err != nil {
		slog.Error("photo handler initialisation failed", "error", err)
		os.Exit(1)
	}

	h := handlers{
		auth:  authHandler,
		user:  userHandler,
		photo: photoHandler,
	}

	h.registerRoutes(mux, middleware.StrictAuth(authService))

	handler := middleware.RequestID(middleware.Logging(middleware.Recover(mux)))

	server := &http.Server{
		Addr:         ":" + conf.APIPort,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		slog.Info("server starting", "port", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("server forced to shut down", "error", err)
		os.Exit(1)
	}
}
