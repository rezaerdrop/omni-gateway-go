<div align="center">

# ⚡ Omni Gateway (Go)

**Ultra-Fast Reverse Proxy, Round-Robin Load Balancer & Token Bucket Rate Limiter**

[![Go CI](https://github.com/rezaerdrop/omni-gateway-go/actions/workflows/ci.yml/badge.svg)](https://github.com/rezaerdrop/omni-gateway-go/actions)
[![Go Version](https://img.shields.io/github/go-mod/go-version/rezaerdrop/omni-gateway-go)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

*Engineered in Go for high throughput, sub-microsecond latency routing, lock-free round-robin load balancing, and per-IP token bucket rate limiting.*

</div>

---

## 🚀 Key Highlights

- **🏎️ Ultra-Low Overhead:** Round-robin peer selection runs at **~50 ns/op** (`23M+ ops/sec`) using atomic lock-free counters.
- **🛡️ Token Bucket Rate Limiting:** Smooth burst control with in-memory per-IP token buckets at **~93 ns/op**.
- **🔄 Active Upstream Health Checks:** Periodic background TCP health pings automatically remove dead upstreams and re-attach recovered backends.
- **🪶 Zero External Dependencies:** 100% Go standard library (`net/http`, `net/http/httputil`, `sync/atomic`). CGO-free, minimal binary footprint (<15MB Docker image).

---

## 📊 Benchmark Results

Running on standard single-thread test harness:

```text
pkg: github.com/rezaerdrop/omni-gateway-go/pkg/balancer
BenchmarkRoundRobinNextPeer-2   	23,749,485	        50.44 ns/op

pkg: github.com/rezaerdrop/omni-gateway-go/pkg/limiter
BenchmarkTokenBucketAllow-2     	12,912,165	        93.10 ns/op
BenchmarkIPRateLimiter-2        	 9,909,552	       126.50 ns/op
```

---

## 🛠️ Installation & Usage

### 1. Run from Source

```bash
# Clone
git clone https://github.com/rezaerdrop/omni-gateway-go.git
cd omni-gateway-go

# Run
go run cmd/main.go \
  -port=8080 \
  -backends="http://127.0.0.1:3000,http://127.0.0.1:3001" \
  -rate=100 \
  -burst=200
```

### 2. Docker

```bash
docker build -t omni-gateway .
docker run -p 8080:8080 -e BACKENDS="http://host.docker.internal:3000" omni-gateway
```

---

## ⚙️ Configuration Flags & Env

| Flag | Env Var | Default | Description |
|---|---|---|---|
| `-port` | `PORT` | `8080` | Port for the gateway proxy listener |
| `-backends` | `BACKENDS` | `http://localhost:8000,...` | Comma-separated upstream targets |
| `-rate` | `RATE` | `100.0` | Allowed refill tokens/sec per client IP |
| `-burst` | `BURST` | `200.0` | Max burst bucket capacity per client IP |
| `-health-interval` | `HEALTH_INTERVAL` | `10s` | Active upstream ping frequency |

---

## 📄 License

Distributed under the MIT License. See `LICENSE` for details.
