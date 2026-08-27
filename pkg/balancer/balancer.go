package balancer

import (
	"errors"
	"net/url"
	"sync"
	"sync/atomic"
)

// Backend represents an upstream server
type Backend struct {
	URL          *url.URL
	Alive        bool
	ReverseProxy any
	mu           sync.RWMutex
}

func (b *Backend) SetAlive(alive bool) {
	b.mu.Lock()
	b.Alive = alive
	b.mu.Unlock()
}

func (b *Backend) IsAlive() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.Alive
}

// LoadBalancer manages upstream pool
type LoadBalancer struct {
	backends []*Backend
	current  uint64
	mu       sync.RWMutex
}

func NewLoadBalancer() *LoadBalancer {
	return &LoadBalancer{
		backends: make([]*Backend, 0),
	}
}

func (lb *LoadBalancer) AddBackend(b *Backend) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.backends = append(lb.backends, b)
}

// GetNextPeer returns next active backend using round-robin
func (lb *LoadBalancer) GetNextPeer() (*Backend, error) {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	n := len(lb.backends)
	if n == 0 {
		return nil, errors.New("no backends available")
	}

	for i := 0; i < n; i++ {
		idx := int(atomic.AddUint64(&lb.current, 1) % uint64(n))
		b := lb.backends[idx]
		if b.IsAlive() {
			return b, nil
		}
	}

	return nil, errors.New("all backends are currently down")
}

func (lb *LoadBalancer) GetAllBackends() []*Backend {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	return lb.backends
}
