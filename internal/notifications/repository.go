package notifications

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const collectionName = "device_tokens"

var ErrDeviceTokenNotFound = errors.New("device token not found")

type Repository struct {
	collection *mongo.Collection
}

func NewRepository(db *mongo.Database) (*Repository, error) {
	repo := &Repository{collection: db.Collection(collectionName)}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := repo.ensureIndexes(ctx); err != nil {
		return nil, err
	}

	return repo, nil
}

func (r *Repository) Upsert(ctx context.Context, device *DeviceToken) (*DeviceToken, error) {
	filter := bson.M{"token": device.Token}
	update := bson.M{
		"$set": bson.M{
			"user_id":          device.UserID,
			"platform":         device.Platform,
			"device_id":        device.DeviceID,
			"app_version":      device.AppVersion,
			"last_seen_at":     device.LastSeenAt,
			"notifications_on": device.NotificationsOn,
			"updated_at":       device.UpdatedAt,
		},
		"$setOnInsert": bson.M{
			"_id":        device.ID,
			"token":      device.Token,
			"created_at": device.CreatedAt,
		},
	}

	opts := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var saved DeviceToken
	if err := r.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&saved); err != nil {
		return nil, fmt.Errorf("upsert device token: %w", err)
	}

	return &saved, nil
}

func (r *Repository) DeleteByUserAndToken(ctx context.Context, userID primitive.ObjectID, token string) error {
	result, err := r.collection.DeleteOne(ctx, bson.M{"user_id": userID, "token": token})
	if err != nil {
		return fmt.Errorf("delete device token: %w", err)
	}

	if result.DeletedCount == 0 {
		return ErrDeviceTokenNotFound
	}

	return nil
}

func (r *Repository) DeleteByTokens(ctx context.Context, tokens []string) error {
	if len(tokens) == 0 {
		return nil
	}

	if _, err := r.collection.DeleteMany(ctx, bson.M{"token": bson.M{"$in": tokens}}); err != nil {
		return fmt.Errorf("delete invalid device tokens: %w", err)
	}

	return nil
}

func (r *Repository) ListByUserID(ctx context.Context, userID primitive.ObjectID) ([]DeviceToken, error) {
	cursor, err := r.collection.Find(ctx, bson.M{
		"user_id":          userID,
		"notifications_on": true,
	}, options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}}))
	if err != nil {
		return nil, fmt.Errorf("list device tokens: %w", err)
	}
	defer cursor.Close(ctx)

	var devices []DeviceToken
	if err := cursor.All(ctx, &devices); err != nil {
		return nil, fmt.Errorf("decode device tokens: %w", err)
	}

	return devices, nil
}

func (r *Repository) ensureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "token", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "updated_at", Value: -1}},
		},
	}

	if _, err := r.collection.Indexes().CreateMany(ctx, indexes); err != nil {
		return fmt.Errorf("create device token indexes: %w", err)
	}

	return nil
}
