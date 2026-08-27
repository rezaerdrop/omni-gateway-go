package proxy

import (
	"net"
	"net/http"
	"net/http/httputil"
	"strings"

	"github.com/rezaerdrop/omni-gateway-go/pkg/balancer"
	"github.com/rezaerdrop/omni-gateway-go/pkg/limiter"
)

type GatewayHandler struct {
	lb      *balancer.LoadBalancer
	limiter *limiter.IPRateLimiter
}

func NewGatewayHandler(lb *balancer.LoadBalancer, rate float64, burst float64) *GatewayHandler {
	return &GatewayHandler{
		lb:      lb,
		limiter: limiter.NewIPRateLimiter(rate, burst),
	}
}

func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	// Check X-Real-IP
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return strings.TrimSpace(xri)
	}
	// Fallback RemoteAddr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (gh *GatewayHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Health endpoint
	if r.URL.Path == "/healthz" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy","service":"omni-gateway-go"}`))
		return
	}

	// 1. Rate Limiting Check
	clientIP := getClientIP(r)
	tb := gh.limiter.GetLimiter(clientIP)
	if !tb.Allow() {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":"Too Many Requests","message":"Rate limit exceeded. Please retry later."}`))
		return
	}

	// 2. Load Balancing to Peer
	peer, err := gh.lb.GetNextPeer()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"Service Unavailable","message":"All upstream backends are down."}`))
		return
	}

	// 3. Reverse Proxy Forward
	rp, ok := peer.ReverseProxy.(*httputil.ReverseProxy)
	if !ok || rp == nil {
		rp = httputil.NewSingleHostReverseProxy(peer.URL)
		peer.ReverseProxy = rp
	}

	// Set standard proxy headers
	r.Header.Set("X-Forwarded-Host", r.Host)
	r.Header.Set("X-Gateway-Engine", "OmniGateway/Go")

	rp.ServeHTTP(w, r)
}
