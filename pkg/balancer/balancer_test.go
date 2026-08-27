package balancer

import (
	"net/url"
	"testing"
)

func TestRoundRobinBalancer(t *testing.T) {
	lb := NewLoadBalancer()
	u1, _ := url.Parse("http://127.0.0.1:8001")
	u2, _ := url.Parse("http://127.0.0.1:8002")

	b1 := &Backend{URL: u1, Alive: true}
	b2 := &Backend{URL: u2, Alive: true}

	lb.AddBackend(b1)
	lb.AddBackend(b2)

	p1, err1 := lb.GetNextPeer()
	p2, err2 := lb.GetNextPeer()
	p3, err3 := lb.GetNextPeer()

	if err1 != nil || err2 != nil || err3 != nil {
		t.Fatalf("Unexpected error getting peers")
	}

	if p1.URL.String() == p2.URL.String() {
		t.Fatalf("Expected round-robin between backends, got %s and %s", p1.URL.String(), p2.URL.String())
	}

	if p1.URL.String() != p3.URL.String() {
		t.Fatalf("Expected p1 to equal p3 in round robin cycle")
	}
}

func BenchmarkRoundRobinNextPeer(b *testing.B) {
	lb := NewLoadBalancer()
	u1, _ := url.Parse("http://127.0.0.1:8001")
	u2, _ := url.Parse("http://127.0.0.1:8002")
	lb.AddBackend(&Backend{URL: u1, Alive: true})
	lb.AddBackend(&Backend{URL: u2, Alive: true})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = lb.GetNextPeer()
	}
}
