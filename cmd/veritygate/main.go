package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"veritygate/internal/api"
	"veritygate/internal/version"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := api.NewServer(api.DefaultConfig())
	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("VerityGate v%s HTTP/SSE API listening on :%s", version.Version, port)
	log.Fatal(httpServer.ListenAndServe())
}
