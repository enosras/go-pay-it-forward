package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := flag.String("port", "8090", "HTTP server port")
	radius := flag.Float64("radius", 5.0, "Default search radius in kilometers")
	flag.Parse()

	// Create and start hub
	hub := NewHub(*radius)
	go hub.Run()

	// Register routes
	RegisterRoutes(hub)

	// Start HTTP server
	addr := fmt.Sprintf(":%s", *port)
	log.Printf("Starting server on %s (default radius: %.2f km)", addr, *radius)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server error: %v", err)
		os.Exit(1)
	}
}
