package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	rediskeys "github.com/afya/afya-api/pkg/cache"
	"github.com/afya/afya-api/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RateLimit(client *redis.Client, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if client == nil || limit <= 0 || window <= 0 {
			c.Next()
			return
		}

		route := c.FullPath()
		if route == "" {
			route = c.Request.URL.Path
		}

		bucket := strconv.FormatInt(time.Now().UTC().Unix()/int64(window.Seconds()), 10)
		key := rediskeys.RateLimitKey(c.ClientIP(), route, bucket)
		ctx := c.Request.Context()

		count, err := client.Incr(ctx, key).Result()
		if err != nil {
			c.Next()
			return
		}

		if count == 1 {
			_ = client.Expire(ctx, key, window).Err()
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", max(limit-int(count), 0)))

		if count > int64(limit) {
			response.Error(c, http.StatusTooManyRequests, "rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}

	return b
}

func WarmRateLimit(ctx context.Context, client *redis.Client) error {
	if client == nil {
		return nil
	}

	return client.Ping(ctx).Err()
}
