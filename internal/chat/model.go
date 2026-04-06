package chat

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Message struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	ConversationID string             `bson:"conversation_id" json:"conversation_id"`
	SenderID       primitive.ObjectID `bson:"sender_id" json:"sender_id"`
	SenderRole     string             `bson:"sender_role" json:"sender_role"`
	RecipientID    primitive.ObjectID `bson:"recipient_id" json:"recipient_id"`
	RecipientRole  string             `bson:"recipient_role" json:"recipient_role"`
	Content        string             `bson:"content" json:"content"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
}
