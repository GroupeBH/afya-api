package notifications

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	ErrDeviceTokenRequired = errors.New("device token is required")
	ErrInvalidPlatform     = errors.New("platform must be one of: android, ios, web")
)

type RegisterDeviceRequest struct {
	DeviceToken string `json:"device_token" binding:"required,min=20,max=4096"`
	Platform    string `json:"platform" binding:"required"`
	DeviceID    string `json:"device_id"`
	AppVersion  string `json:"app_version"`
}

type UnregisterDeviceRequest struct {
	DeviceToken string `json:"device_token" binding:"required,min=20,max=4096"`
}

type Service struct {
	repo     deviceStore
	provider Provider
}

type deviceStore interface {
	Upsert(ctx context.Context, device *DeviceToken) (*DeviceToken, error)
	DeleteByUserAndToken(ctx context.Context, userID primitive.ObjectID, token string) error
	DeleteByTokens(ctx context.Context, tokens []string) error
	ListByUserID(ctx context.Context, userID primitive.ObjectID) ([]DeviceToken, error)
}

func NewService(repo deviceStore, provider Provider) *Service {
	return &Service{
		repo:     repo,
		provider: provider,
	}
}

func (s *Service) RegisterDevice(ctx context.Context, userID primitive.ObjectID, req RegisterDeviceRequest) (*DeviceToken, error) {
	token := strings.TrimSpace(req.DeviceToken)
	if token == "" {
		return nil, ErrDeviceTokenRequired
	}

	platform, err := normalizePlatform(req.Platform)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	device := &DeviceToken{
		ID:              primitive.NewObjectID(),
		UserID:          userID,
		Token:           token,
		Platform:        platform,
		DeviceID:        strings.TrimSpace(req.DeviceID),
		AppVersion:      strings.TrimSpace(req.AppVersion),
		LastSeenAt:      now,
		NotificationsOn: true,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	return s.repo.Upsert(ctx, device)
}

func (s *Service) UnregisterDevice(ctx context.Context, userID primitive.ObjectID, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return ErrDeviceTokenRequired
	}

	return s.repo.DeleteByUserAndToken(ctx, userID, token)
}

func (s *Service) SendToUser(ctx context.Context, userID primitive.ObjectID, message PushMessage) error {
	devices, err := s.repo.ListByUserID(ctx, userID)
	if err != nil {
		return err
	}

	if len(devices) == 0 {
		return nil
	}

	tokens := make([]string, 0, len(devices))
	for _, item := range devices {
		if strings.TrimSpace(item.Token) == "" {
			continue
		}

		tokens = append(tokens, item.Token)
	}

	if len(tokens) == 0 {
		return nil
	}

	invalidTokens, err := s.provider.Send(ctx, tokens, message)
	if len(invalidTokens) > 0 {
		_ = s.repo.DeleteByTokens(ctx, invalidTokens)
	}

	return err
}

func normalizePlatform(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "android":
		return "android", nil
	case "ios":
		return "ios", nil
	case "web":
		return "web", nil
	default:
		return "", ErrInvalidPlatform
	}
}
