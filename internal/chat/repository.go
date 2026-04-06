package chat

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/afya/afya-api/pkg/pagination"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const collectionName = "messages"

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

func (r *Repository) Create(ctx context.Context, message *Message) error {
	if _, err := r.collection.InsertOne(ctx, message); err != nil {
		return fmt.Errorf("insert message: %w", err)
	}

	return nil
}

func (r *Repository) ListByConversation(ctx context.Context, conversationID string, opts pagination.Options) ([]Message, int64, error) {
	filter := bson.M{"conversation_id": conversationID}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("count messages: %w", err)
	}

	cursor, err := r.collection.Find(ctx, filter, options.Find().
		SetSkip(opts.Skip).
		SetLimit(opts.Limit).
		SetSort(bson.D{{Key: "created_at", Value: 1}}))
	if err != nil {
		return nil, 0, fmt.Errorf("list messages: %w", err)
	}
	defer cursor.Close(ctx)

	var messages []Message
	if err := cursor.All(ctx, &messages); err != nil {
		return nil, 0, fmt.Errorf("decode messages: %w", err)
	}

	return messages, total, nil
}

func ConversationID(userA, userB primitive.ObjectID) string {
	parts := []string{userA.Hex(), userB.Hex()}
	sort.Strings(parts)
	return strings.Join(parts, ":")
}

func (r *Repository) ensureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "conversation_id", Value: 1}, {Key: "created_at", Value: 1}},
		},
	}

	if _, err := r.collection.Indexes().CreateMany(ctx, indexes); err != nil {
		return fmt.Errorf("create message indexes: %w", err)
	}

	return nil
}
