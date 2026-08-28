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
	lb         *balancer.LoadBalancer
	limiter    *limiter.IPRateLimiter
	trustProxy bool // only trust X-Forwarded-For when behind a trusted reverse proxy
}

func NewGatewayHandler(lb *balancer.LoadBalancer, rate float64, burst float64, trustProxy bool) *GatewayHandler {
	return &GatewayHandler{
		lb:         lb,
		limiter:    limiter.NewIPRateLimiter(rate, burst),
		trustProxy: trustProxy,
	}
}

// getClientIP returns the true client IP. By default it uses RemoteAddr only
// (unspoofable). X-Forwarded-For is honored ONLY when the gateway sits behind
// a trusted proxy and trustProxy is enabled, otherwise it is a trivial
// rate-limit bypass vector.
func (gh *GatewayHandler) getClientIP(r *http.Request) string {
	if gh.trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			if parts := strings.Split(xff, ","); len(parts) > 0 {
				if ip := strings.TrimSpace(parts[0]); ip != "" {
					return ip
				}
			}
		}
		if xri := r.Header.Get("X-Real-IP"); xri != "" {
			return strings.TrimSpace(xri)
		}
	}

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
	clientIP := gh.getClientIP(r)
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

	r.Header.Set("X-Forwarded-Host", r.Host)
	r.Header.Set("X-Gateway-Engine", "OmniGateway/Go")

	rp.ServeHTTP(w, r)
}
