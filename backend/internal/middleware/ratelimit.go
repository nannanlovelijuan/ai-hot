package middleware

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// ipLimiter 持有单个 IP 的限流器。
type ipLimiter struct {
	limiter *rate.Limiter
}

// limiterStore 按 IP 存储限流器，并发安全。
type limiterStore struct {
	mu       sync.Mutex
	limiters map[string]*ipLimiter
	r        rate.Limit
	burst    int
}

func newLimiterStore(r rate.Limit, burst int) *limiterStore {
	return &limiterStore{
		limiters: make(map[string]*ipLimiter),
		r:        r,
		burst:    burst,
	}
}

func (s *limiterStore) get(ip string) *rate.Limiter {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.limiters[ip]
	if !ok {
		l = &ipLimiter{limiter: rate.NewLimiter(s.r, s.burst)}
		s.limiters[ip] = l
	}
	return l.limiter
}

var (
	// 100 req/min = 100/60 per second，burst=20
	apiStore = newLimiterStore(rate.Limit(100.0/60.0), 20)
	// 300 req/min = 300/60 per second，burst=50
	imgStore = newLimiterStore(rate.Limit(300.0/60.0), 50)
)

func rateLimitMiddleware(store *limiterStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !store.get(ip).Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}

// APIRateLimit 对 /api/* 路由执行 100 req/min per-IP 限流。
func APIRateLimit() gin.HandlerFunc {
	return rateLimitMiddleware(apiStore)
}

// ImgProxyRateLimit 对 /api/img-proxy 路由执行 300 req/min per-IP 限流。
func ImgProxyRateLimit() gin.HandlerFunc {
	return rateLimitMiddleware(imgStore)
}
