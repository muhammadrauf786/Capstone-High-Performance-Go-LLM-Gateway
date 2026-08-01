package main

import (
	"log"
	"net/http"
	"time"

	"github.com/ShahzadSial/llm-gateway/gateway"
)

func main() {
	// Configuration
	upstreamURL := "https://api.openai.com" // Replace with any LLM provider
	authToken := "my-secret-token"          // In production, load from env var

	// Rate limiter: 5 requests per second capacity per IP
	ipLimiter := gateway.NewIPRateLimiter(5, time.Second/5)

	proxyServer, err := gateway.NewProxyServer(upstreamURL, ipLimiter, authToken)
	if err != nil {
		log.Fatalf("Failed to initialize proxy server: %v", err)
	}

	http.Handle("/v1/chat/completions", proxyServer)

	port := ":8080"
	log.Printf("Capstone High Performance Go LLM Gateway starting on port %s", port)
	log.Printf("Proxying requests to %s", upstreamURL)
	
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
