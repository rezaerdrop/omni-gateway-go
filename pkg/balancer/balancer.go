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
}

func NewLoadBalancer() *LoadBalancer {
	return &LoadBalancer{
		backends: make([]*Backend, 0),
	}
}

func (lb *LoadBalancer) AddBackend(b *Backend) {
	lb.backends = append(lb.backends, b)
}

func (lb *LoadBalancer) NextIndex() int {
	return int(atomic.AddUint64(&lb.current, 1) % uint64(len(lb.backends)))
}

// GetNextPeer returns next active backend using lock-free atomic round-robin
func (lb *LoadBalancer) GetNextPeer() (*Backend, error) {
	if len(lb.backends) == 0 {
		return nil, errors.New("no backends available")
	}

	next := lb.NextIndex()
	l := len(lb.backends) + next

	for i := next; i < l; i++ {
		idx := i % len(lb.backends)
		if lb.backends[idx].IsAlive() {
			if i != next {
				atomic.StoreUint64(&lb.current, uint64(idx))
			}
			return lb.backends[idx], nil
		}
	}

	return nil, errors.New("all backends are currently down")
}

func (lb *LoadBalancer) GetAllBackends() []*Backend {
	return lb.backends
}
