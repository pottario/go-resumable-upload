package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"

	file "github.com/adhikag24/go-resumable-upload/file/impl"
	uploaderHttp "github.com/adhikag24/go-resumable-upload/interface/http"
)

func main() {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt)
	signal.Notify(ch, syscall.SIGTERM)

	go func() {
		oscall := <-ch
		slog.Warn("system call:", oscall)
		cancel()
	}()

	uploaderHttp := wireDependency()

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: newHttpHandler(uploaderHttp),
	}

	go func() {
		slog.InfoContext(ctx, "HTTP server listen at port :8080")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("failed to listen and server", slog.Any("error", err))
			panic("failed to listen and server")
		}
	}()

	<-ctx.Done()

	gracefulShutdownPeriod := 30 * time.Second
	shutdownCtx, cancel := context.WithTimeout(context.Background(), gracefulShutdownPeriod)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		slog.Error("failed to shutdown http server gracefully", slog.Any("error", err))
	}
}

func newHttpHandler(uploaderHttp uploaderHttp.UploaderHttp) http.Handler {
	mux := mux.NewRouter()
	mux.HandleFunc("/api/v1/binary", uploaderHttp.BinaryUpload()).Methods(http.MethodPost)
	return mux
}

func wireDependency() uploaderHttp.UploaderHttp {
	uploaderService := file.NewFileUploader()
	uploaderHttp := uploaderHttp.NewUploader(uploaderService)
	return uploaderHttp
}
