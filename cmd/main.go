package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/rezaerdrop/omni-gateway-go/pkg/balancer"
	"github.com/rezaerdrop/omni-gateway-go/pkg/health"
	"github.com/rezaerdrop/omni-gateway-go/pkg/proxy"
)

func main() {
	var port int
	var backendsList string
	var rateLimit float64
	var burstLimit float64
	var healthInterval time.Duration
	var trustProxy bool

	flag.IntVar(&port, "port", 8080, "Gateway listener port")
	flag.StringVar(&backendsList, "backends", "http://localhost:8000,http://localhost:8001", "Comma-separated upstream backend URLs")
	flag.Float64Var(&rateLimit, "rate", 100.0, "Allowed requests per second per IP")
	flag.Float64Var(&burstLimit, "burst", 200.0, "Allowed token burst capacity per IP")
	flag.DurationVar(&healthInterval, "health-interval", 10*time.Second, "Health check interval for backends")
	flag.BoolVar(&trustProxy, "trust-proxy", false, "Trust X-Forwarded-For/X-Real-IP headers (enable ONLY behind a trusted reverse proxy)")
	flag.Parse()

	// Env fallback
	if envPort := os.Getenv("PORT"); envPort != "" {
		fmt.Sscanf(envPort, "%d", &port)
	}
	if envBackends := os.Getenv("BACKENDS"); envBackends != "" {
		backendsList = envBackends
	}

	lb := balancer.NewLoadBalancer()
	for _, b := range strings.Split(backendsList, ",") {
		raw := strings.TrimSpace(b)
		if raw == "" {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil {
			log.Fatalf("Invalid backend URL %s: %v", raw, err)
		}
		lb.AddBackend(&balancer.Backend{
			URL:   u,
			Alive: true,
		})
		log.Printf("[OmniGateway] Registered backend: %s", u.String())
	}

	// Start background health checking
	health.StartHealthCheck(lb, healthInterval)

	handler := proxy.NewGatewayHandler(lb, rateLimit, burstLimit, trustProxy)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("🚀 Omni Gateway running on http://0.0.0.0:%d (Rate: %.0f rps, Burst: %.0f)", port, rateLimit, burstLimit)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
}
