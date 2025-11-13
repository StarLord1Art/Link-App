package main

import (
	"LinkApp/internal/infrastructure/api"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	mux := http.NewServeMux()
	linkHandler := api.LinkHandler{}
	linkHandler.InitializeLinksStorage()

	mux.HandleFunc("POST /short-link/creation", linkHandler.CreateShortLink)

	mux.HandleFunc("GET /s/", linkHandler.UseShortLink)

	handler := api.EnableCORS(mux)

	server := &http.Server{
		Addr:    ":8081",
		Handler: handler,
	}
	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Println(err)
		}
	}()

	osSignals := make(chan os.Signal, 1)
	signal.Notify(osSignals, os.Interrupt, syscall.SIGTERM)
	<-osSignals
	log.Println("Graceful shutdown...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := server.Shutdown(ctx)
	if err != nil {
		log.Println(err)
	}
}
