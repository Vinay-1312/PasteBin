package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/snipshare/snipshare/pkg/response"
)

type RateLimiter struct {
	rdb *redis.Client
}

func NewRateLimiter(rdb *redis.Client) *RateLimiter {
	return &RateLimiter{rdb: rdb}
}

// RateLimit applies a sliding window rate limit.
// limit is requests per window (1 minute).
func (rl *RateLimiter) RateLimit(limit int, keyPrefix string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientKey := keyPrefix + ":" + clientIP(r)
			window := time.Minute
			now := time.Now()
			windowStart := now.Add(-window)

			pipe := rl.rdb.Pipeline()
			pipe.ZRemRangeByScore(r.Context(), clientKey, "0", strconv.FormatInt(windowStart.UnixMilli(), 10))
			pipe.ZCard(r.Context(), clientKey)
			pipe.ZAdd(r.Context(), clientKey, redis.Z{Score: float64(now.UnixMilli()), Member: fmt.Sprintf("%d", now.UnixNano())})
			pipe.Expire(r.Context(), clientKey, window)
			cmds, err := pipe.Exec(r.Context())
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			count := cmds[1].(*redis.IntCmd).Val()
			reset := now.Add(window).Unix()

			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
			w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(max64(0, int64(limit)-count), 10))
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset, 10))

			if count > int64(limit) {
				response.Error(w, http.StatusTooManyRequests, "rate_limited", "Too many requests")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return ip
	}
	return r.RemoteAddr
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
