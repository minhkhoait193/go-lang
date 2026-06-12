package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"
	"user-management-api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"golang.org/x/time/rate"
)

type Client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	clients = make(map[string]*Client) // luu thong tin cac client
	mu      sync.Mutex                 //
)

// ab -n 20 -c 1 -H "x-api-key:0d5a6ca7-d0ed-47ba-b51e-d9283b93abaf" http://localhost:8080/api/v1/users
// hey -n 20 -c 1 -H "x-api-key:0d5a6ca7-d0ed-47ba-b51e-d9283b93abaf" http://localhost:8080/api/v1/users
func RateLimitingMiddleware(ratelimitLogger *zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := GetClientIP(c)
		limiter := GetRateLimiter(ip)
		if !limiter.Allow() {
			if ShouldLogRateLimit(ip) {
				ratelimitLogger.Warn().
					Str("Path", c.Request.URL.Path).
					Str("ClientIP", c.ClientIP()).
					Str("Method", c.Request.Method).
					Str("query", c.Request.URL.RawQuery).
					Str("referer", c.Request.Referer()).
					Str("host", c.Request.Host).
					Str("remote_addr", c.Request.RemoteAddr).
					Str("request_uri", c.Request.RequestURI).
					Interface("header", c.Request.Header).
					Msg("Rate limit:Too many requests")
			}

			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":   "Too many requests",
				"message": "Please try again later",
			})
			return
		}

		c.Next() // Call the next handler in the chain

	}
}

func GetRateLimiter(ip string) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()
	client, exist := clients[ip]
	if !exist {
		Rqpersecond := utils.GetEnv("RATE_LIMITER_REQUEST", "5")
		burst := utils.GetEnv("RATE_LIMITER_REQUEST_BRUST", "10")

		RqpersecondF, err := strconv.Atoi(Rqpersecond)
		if err != nil {
			panic("invalid request per second: " + err.Error())
		}
		burstF, err := strconv.Atoi(burst)
		if err != nil {
			panic("invalid burst: " + err.Error())
		}

		limiter := rate.NewLimiter(rate.Limit(RqpersecondF), burstF)

		newClient := &Client{
			limiter:  limiter,
			lastSeen: time.Now(),
		}
		clients[ip] = newClient
		return limiter
	}
	client.lastSeen = time.Now()
	return client.limiter
}

// ab -n 20 -c 1 -H "x-api-key:0d5a6ca7-d0ed-47ba-b51e-d9283b93abaf" http://localhost:8080/api/v1/news/aaaa-qweqwe-we
//hey -n 20 -c 1 -H "x-api-key:0d5a6ca7-d0ed-47ba-b51e-d9283b93abaf" http://localhost:8080/api/v1/users

func CleanUpClients() {
	for {
		time.Sleep(time.Minute)
		mu.Lock()
		for ip, client := range clients {
			if time.Since(client.lastSeen) > 3*time.Minute {
				delete(clients, ip)
			}
		}
		mu.Unlock()
	}
}

func GetClientIP(c *gin.Context) string {
	ip := c.ClientIP()
	if ip == "" {
		ip = c.Request.RemoteAddr
	}
	return ip
}

var ratelimitLogCache = sync.Map{}

const rateLimitLogTTL = 3 * time.Second

func ShouldLogRateLimit(ip string) bool {
	now := time.Now()
	if val, ok := ratelimitLogCache.Load(ip); ok {
		if t, ok := val.(time.Time); ok && now.Sub(t) < rateLimitLogTTL {
			return false // return false để tránh log
		}
	}
	ratelimitLogCache.Store(ip, now)
	return true
}
