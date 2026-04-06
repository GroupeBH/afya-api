package notifications

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type DeviceToken struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID          primitive.ObjectID `bson:"user_id" json:"user_id"`
	Token           string             `bson:"token" json:"token"`
	Platform        string             `bson:"platform" json:"platform"`
	DeviceID        string             `bson:"device_id,omitempty" json:"device_id,omitempty"`
	AppVersion      string             `bson:"app_version,omitempty" json:"app_version,omitempty"`
	LastSeenAt      time.Time          `bson:"last_seen_at" json:"last_seen_at"`
	NotificationsOn bool               `bson:"notifications_on" json:"notifications_on"`
	CreatedAt       time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time          `bson:"updated_at" json:"updated_at"`
}

type PushMessage struct {
	Title string
	Body  string
	Data  map[string]string
}
