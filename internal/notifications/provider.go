package notifications

import (
	"context"
	"errors"
	"fmt"
	"strings"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"github.com/afya/afya-api/config"
	"google.golang.org/api/option"
)

type Provider interface {
	Send(ctx context.Context, tokens []string, message PushMessage) ([]string, error)
}

func NewProvider(ctx context.Context, cfg config.FCMConfig) (Provider, error) {
	if !cfg.Enabled {
		return noopProvider{}, nil
	}

	if strings.TrimSpace(cfg.CredentialsFile) == "" {
		return nil, errors.New("fcm credentials file is required when FCM is enabled")
	}

	app, err := firebase.NewApp(ctx, &firebase.Config{
		ProjectID: cfg.ProjectID,
	}, option.WithCredentialsFile(cfg.CredentialsFile))
	if err != nil {
		return nil, fmt.Errorf("initialize firebase app: %w", err)
	}

	client, err := app.Messaging(ctx)
	if err != nil {
		return nil, fmt.Errorf("initialize firebase messaging: %w", err)
	}

	return &fcmProvider{client: client}, nil
}

type noopProvider struct{}

func (noopProvider) Send(_ context.Context, _ []string, _ PushMessage) ([]string, error) {
	return nil, nil
}

type fcmProvider struct {
	client *messaging.Client
}

func (p *fcmProvider) Send(ctx context.Context, tokens []string, message PushMessage) ([]string, error) {
	if len(tokens) == 0 {
		return nil, nil
	}

	payload := &messaging.MulticastMessage{
		Tokens: tokens,
		Data:   cloneData(message.Data),
		Notification: &messaging.Notification{
			Title: message.Title,
			Body:  message.Body,
		},
	}

	result, err := p.client.SendEachForMulticast(ctx, payload)
	if err != nil {
		return nil, fmt.Errorf("send fcm notification: %w", err)
	}

	invalid := make([]string, 0)
	for idx, item := range result.Responses {
		if item == nil || item.Success || item.Error == nil {
			continue
		}

		if isInvalidTokenError(item.Error) {
			invalid = append(invalid, tokens[idx])
		}
	}

	return invalid, nil
}

func cloneData(data map[string]string) map[string]string {
	if len(data) == 0 {
		return nil
	}

	cloned := make(map[string]string, len(data))
	for key, value := range data {
		cloned[key] = value
	}

	return cloned
}

func isInvalidTokenError(err error) bool {
	if err == nil {
		return false
	}

	message := strings.ToLower(err.Error())
	return strings.Contains(message, "registration-token-not-registered") ||
		strings.Contains(message, "registration token is not a valid fcm registration token") ||
		strings.Contains(message, "invalid registration token")
}
