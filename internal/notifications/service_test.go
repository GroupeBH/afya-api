package notifications

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type fakeStore struct {
	upserted      *DeviceToken
	listItems     []DeviceToken
	deletedTokens []string
	deleteErr     error
}

func (f *fakeStore) Upsert(_ context.Context, device *DeviceToken) (*DeviceToken, error) {
	f.upserted = device
	return device, nil
}

func (f *fakeStore) DeleteByUserAndToken(_ context.Context, _ primitive.ObjectID, _ string) error {
	return f.deleteErr
}

func (f *fakeStore) DeleteByTokens(_ context.Context, tokens []string) error {
	f.deletedTokens = append(f.deletedTokens, tokens...)
	return nil
}

func (f *fakeStore) ListByUserID(_ context.Context, _ primitive.ObjectID) ([]DeviceToken, error) {
	return f.listItems, nil
}

type fakeProvider struct {
	receivedTokens []string
	receivedBody   string
	invalidTokens  []string
	err            error
}

func (f *fakeProvider) Send(_ context.Context, tokens []string, message PushMessage) ([]string, error) {
	f.receivedTokens = append(f.receivedTokens, tokens...)
	f.receivedBody = message.Body
	return f.invalidTokens, f.err
}

func TestRegisterDeviceNormalizesPlatform(t *testing.T) {
	store := &fakeStore{}
	service := NewService(store, noopProvider{})

	userID := primitive.NewObjectID()
	device, err := service.RegisterDevice(context.Background(), userID, RegisterDeviceRequest{
		DeviceToken: "token-12345678901234567890",
		Platform:    "ANDROID",
		DeviceID:    "device-1",
		AppVersion:  "1.0.0",
	})
	if err != nil {
		t.Fatalf("RegisterDevice() error = %v", err)
	}

	if device.Platform != "android" {
		t.Fatalf("expected platform to be normalized, got %q", device.Platform)
	}

	if store.upserted == nil || store.upserted.UserID != userID {
		t.Fatalf("expected device to be persisted for user %s", userID.Hex())
	}
}

func TestRegisterDeviceRejectsInvalidPlatform(t *testing.T) {
	service := NewService(&fakeStore{}, noopProvider{})

	_, err := service.RegisterDevice(context.Background(), primitive.NewObjectID(), RegisterDeviceRequest{
		DeviceToken: "token-12345678901234567890",
		Platform:    "desktop",
	})
	if !errors.Is(err, ErrInvalidPlatform) {
		t.Fatalf("expected ErrInvalidPlatform, got %v", err)
	}
}

func TestSendToUserRemovesInvalidTokens(t *testing.T) {
	store := &fakeStore{
		listItems: []DeviceToken{
			{Token: "token-a"},
			{Token: "token-b"},
		},
	}
	provider := &fakeProvider{
		invalidTokens: []string{"token-b"},
	}
	service := NewService(store, provider)

	err := service.SendToUser(context.Background(), primitive.NewObjectID(), PushMessage{
		Title: "Nouveau message",
		Body:  "Bonjour",
	})
	if err != nil {
		t.Fatalf("SendToUser() error = %v", err)
	}

	if len(provider.receivedTokens) != 2 {
		t.Fatalf("expected 2 tokens to be sent, got %d", len(provider.receivedTokens))
	}

	if len(store.deletedTokens) != 1 || store.deletedTokens[0] != "token-b" {
		t.Fatalf("expected invalid token to be removed, got %#v", store.deletedTokens)
	}
}
