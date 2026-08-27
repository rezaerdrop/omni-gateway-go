package health

import (
	"log"
	"net"
	"time"

	"github.com/rezaerdrop/omni-gateway-go/pkg/balancer"
)

// StartHealthCheck starts a background routine to ping upstream backends.
func StartHealthCheck(lb *balancer.LoadBalancer, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			for _, b := range lb.GetAllBackends() {
				alive := isBackendAlive(b.URL.Host)
				b.SetAlive(alive)
				if !alive {
					log.Printf("[HealthCheck] Backend %s is DOWN", b.URL.String())
				}
			}
		}
	}()
}

func isBackendAlive(host string) bool {
	timeout := 2 * time.Second
	conn, err := net.DialTimeout("tcp", host, timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
