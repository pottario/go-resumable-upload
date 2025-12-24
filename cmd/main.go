package main

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/adhikag24/go-resumable-upload/controller"
	"github.com/adhikag24/go-resumable-upload/storage"
	"github.com/gorilla/mux"
)

func main() {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	mux := mux.NewRouter()
	apiRouter := mux.PathPrefix("/api").Subrouter()
	apiV3Router := apiRouter.PathPrefix("/v3").Subrouter()

	storage := storage.NewStorage()
	controller := controller.New(storage)

	apiV3Router.HandleFunc("/files", controller.CreateUpload()).Methods(http.MethodPost)
	apiV3Router.HandleFunc("/files/{file_id}", controller.GetOffset()).Methods(http.MethodHead)
	apiV3Router.HandleFunc("/files/{file_id}", controller.ResumeUpload()).Methods(http.MethodPatch)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: apiRouter,
	}

	go func() {
		slog.Info("starting resumable server at port :8080")

		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()

	<-ctx.Done()
}
