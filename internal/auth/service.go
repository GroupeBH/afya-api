package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/afya/afya-api/internal/users"
	rediskeys "github.com/afya/afya-api/pkg/cache"
	"github.com/afya/afya-api/pkg/password"
	"github.com/afya/afya-api/pkg/token"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	ErrInvalidCredentials   = errors.New("invalid phone or password")
	ErrInvalidRole          = errors.New("invalid role")
	ErrRefreshTokenInvalid  = errors.New("invalid refresh token")
	ErrRefreshSessionClosed = errors.New("refresh session has expired")
)

type RegisterRequest struct {
	Phone    string `json:"phone" binding:"required,min=8,max=20"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	Role     string `json:"role" binding:"required,oneof=PATIENT DOCTOR"`
}

type LoginRequest struct {
	Phone    string `json:"phone" binding:"required,min=8,max=20"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type Response struct {
	User   *users.User      `json:"user"`
	Tokens *token.TokenPair `json:"tokens"`
}

type Service struct {
	users  *users.Repository
	tokens *token.Manager
	redis  *redis.Client
}

func NewService(userRepo *users.Repository, tokens *token.Manager, redis *redis.Client) *Service {
	return &Service{
		users:  userRepo,
		tokens: tokens,
		redis:  redis,
	}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*Response, error) {
	role := users.Role(strings.ToUpper(strings.TrimSpace(req.Role)))
	if !role.IsValid() {
		return nil, ErrInvalidRole
	}

	phone := sanitizePhone(req.Phone)

	if _, err := s.users.GetByPhone(ctx, phone); err == nil {
		return nil, users.ErrPhoneTaken
	} else if !errors.Is(err, users.ErrUserNotFound) {
		return nil, err
	}

	hash, err := password.Hash(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	now := time.Now().UTC()
	user := &users.User{
		ID:           primitive.NewObjectID(),
		Phone:        phone,
		PasswordHash: hash,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}

	tokenPair, err := s.tokens.GenerateTokenPair(user.ID.Hex(), user.Role.String())
	if err != nil {
		return nil, fmt.Errorf("generate tokens: %w", err)
	}

	if err := s.storeRefreshSession(ctx, tokenPair, user.ID.Hex()); err != nil {
		return nil, err
	}

	return &Response{
		User:   user,
		Tokens: tokenPair,
	}, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*Response, error) {
	phone := sanitizePhone(req.Phone)

	user, err := s.users.GetByPhone(ctx, phone)
	if err != nil {
		if errors.Is(err, users.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}

		return nil, err
	}

	if err := password.Compare(user.PasswordHash, req.Password); err != nil {
		return nil, ErrInvalidCredentials
	}

	tokenPair, err := s.tokens.GenerateTokenPair(user.ID.Hex(), user.Role.String())
	if err != nil {
		return nil, fmt.Errorf("generate tokens: %w", err)
	}

	if err := s.storeRefreshSession(ctx, tokenPair, user.ID.Hex()); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	if err := s.users.UpdateLastLogin(ctx, user.ID, now); err != nil {
		return nil, err
	}
	user.LastLoginAt = &now
	user.UpdatedAt = now

	return &Response{
		User:   user,
		Tokens: tokenPair,
	}, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (*Response, error) {
	claims, err := s.tokens.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, ErrRefreshTokenInvalid
	}

	if s.redis == nil {
		return nil, ErrRefreshSessionClosed
	}

	sessionKey := rediskeys.RefreshSessionKey(claims.SessionID)
	storedUserID, err := s.redis.Get(ctx, sessionKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrRefreshSessionClosed
		}

		return nil, fmt.Errorf("load refresh session: %w", err)
	}

	if storedUserID != claims.Subject {
		return nil, ErrRefreshTokenInvalid
	}

	userID, err := primitive.ObjectIDFromHex(claims.Subject)
	if err != nil {
		return nil, ErrRefreshTokenInvalid
	}

	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if err := s.redis.Del(ctx, sessionKey).Err(); err != nil {
		return nil, fmt.Errorf("revoke refresh session: %w", err)
	}

	tokenPair, err := s.tokens.GenerateTokenPair(user.ID.Hex(), user.Role.String())
	if err != nil {
		return nil, fmt.Errorf("generate tokens: %w", err)
	}

	if err := s.storeRefreshSession(ctx, tokenPair, user.ID.Hex()); err != nil {
		return nil, err
	}

	return &Response{
		User:   user,
		Tokens: tokenPair,
	}, nil
}

func (s *Service) Logout(ctx context.Context, accessJTI string, accessExpiry time.Time, refreshToken string) error {
	if s.redis != nil && accessJTI != "" && !accessExpiry.IsZero() {
		ttl := time.Until(accessExpiry)
		if ttl > 0 {
			if err := s.redis.Set(ctx, rediskeys.AccessBlacklistKey(accessJTI), "1", ttl).Err(); err != nil {
				return fmt.Errorf("blacklist access token: %w", err)
			}
		}
	}

	if strings.TrimSpace(refreshToken) == "" || s.redis == nil {
		return nil
	}

	claims, err := s.tokens.ParseRefreshToken(refreshToken)
	if err != nil {
		return ErrRefreshTokenInvalid
	}

	if err := s.redis.Del(ctx, rediskeys.RefreshSessionKey(claims.SessionID)).Err(); err != nil {
		return fmt.Errorf("revoke refresh session: %w", err)
	}

	return nil
}

func (s *Service) storeRefreshSession(ctx context.Context, pair *token.TokenPair, userID string) error {
	if s.redis == nil {
		return nil
	}

	ttl := time.Until(pair.RefreshExpiresAt)
	if ttl <= 0 {
		return ErrRefreshSessionClosed
	}

	if err := s.redis.Set(ctx, rediskeys.RefreshSessionKey(pair.SessionID), userID, ttl).Err(); err != nil {
		return fmt.Errorf("store refresh session: %w", err)
	}

	return nil
}

func sanitizePhone(phone string) string {
	replacer := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "")
	return strings.TrimSpace(replacer.Replace(phone))
}
