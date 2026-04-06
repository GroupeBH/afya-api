package middleware

import (
	"errors"
	"net/http"
	"strings"
	"time"

	rediskeys "github.com/afya/afya-api/pkg/cache"
	"github.com/afya/afya-api/pkg/response"
	"github.com/afya/afya-api/pkg/token"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	userIDKey      = "user_id"
	userRoleKey    = "user_role"
	tokenJTIKey    = "token_jti"
	tokenExpKey    = "token_exp"
	bearerTokenKey = "bearer_token"
)

type Auth struct {
	tokens *token.Manager
	redis  *redis.Client
}

func NewAuth(tokens *token.Manager, redis *redis.Client) *Auth {
	return &Auth{
		tokens: tokens,
		redis:  redis,
	}
}

func (a *Auth) Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		rawToken := extractBearerToken(c.GetHeader("Authorization"))
		if rawToken == "" {
			response.Error(c, http.StatusUnauthorized, "missing bearer token")
			c.Abort()
			return
		}

		claims, err := a.tokens.ParseAccessToken(rawToken)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "invalid access token")
			c.Abort()
			return
		}

		if a.redis != nil {
			blacklisted, err := a.redis.Exists(c.Request.Context(), rediskeys.AccessBlacklistKey(claims.JTI)).Result()
			if err == nil && blacklisted > 0 {
				response.Error(c, http.StatusUnauthorized, "access token has been revoked")
				c.Abort()
				return
			}
		}

		c.Set(userIDKey, claims.Subject)
		c.Set(userRoleKey, claims.Role)
		c.Set(tokenJTIKey, claims.JTI)
		c.Set(tokenExpKey, claims.ExpiresAt.Time)
		c.Set(bearerTokenKey, rawToken)
		c.Next()
	}
}

func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(c *gin.Context) {
		role := CurrentUserRole(c)
		if _, ok := allowed[role]; !ok {
			response.Error(c, http.StatusForbidden, "insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

func CurrentUserID(c *gin.Context) (primitive.ObjectID, error) {
	raw, exists := c.Get(userIDKey)
	if !exists {
		return primitive.NilObjectID, errors.New("user id not found in context")
	}

	userID, ok := raw.(string)
	if !ok {
		return primitive.NilObjectID, errors.New("invalid user id type")
	}

	return primitive.ObjectIDFromHex(userID)
}

func CurrentUserRole(c *gin.Context) string {
	raw, exists := c.Get(userRoleKey)
	if !exists {
		return ""
	}

	role, ok := raw.(string)
	if !ok {
		return ""
	}

	return role
}

func CurrentTokenJTI(c *gin.Context) string {
	raw, exists := c.Get(tokenJTIKey)
	if !exists {
		return ""
	}

	jti, _ := raw.(string)
	return jti
}

func CurrentTokenExpiry(c *gin.Context) time.Time {
	raw, exists := c.Get(tokenExpKey)
	if !exists {
		return time.Time{}
	}

	expiresAt, _ := raw.(time.Time)
	return expiresAt
}

func CurrentBearerToken(c *gin.Context) string {
	raw, exists := c.Get(bearerTokenKey)
	if !exists {
		return ""
	}

	token, _ := raw.(string)
	return token
}

func extractBearerToken(header string) string {
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}

	return strings.TrimSpace(parts[1])
}
