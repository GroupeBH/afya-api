package chat

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/afya/afya-api/internal/notifications"
	"github.com/afya/afya-api/internal/patients"
	"github.com/afya/afya-api/internal/users"
	"github.com/afya/afya-api/pkg/pagination"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ErrConversationNotAllowed = errors.New("conversation is not allowed")

type SendMessageRequest struct {
	RecipientID string `json:"recipient_id" binding:"required"`
	Content     string `json:"content" binding:"required,min=1,max=2000"`
}

type userReader interface {
	GetByID(ctx context.Context, id primitive.ObjectID) (*users.User, error)
}

type patientAccess interface {
	GetByUserID(ctx context.Context, userID primitive.ObjectID) (*patients.Patient, error)
	HasDoctor(ctx context.Context, patientID, doctorID primitive.ObjectID) (bool, error)
}

type doctorResolver interface {
	ResolveProfileIDByUserID(ctx context.Context, userID primitive.ObjectID) (primitive.ObjectID, error)
}

type notifier interface {
	SendToUser(ctx context.Context, userID primitive.ObjectID, message notifications.PushMessage) error
}

type Service struct {
	repo     *Repository
	users    userReader
	patients patientAccess
	doctors  doctorResolver
	notifier notifier
}

func NewService(repo *Repository, userRepo userReader, patientRepo patientAccess, doctorRepo doctorResolver, notifier notifier) *Service {
	return &Service{
		repo:     repo,
		users:    userRepo,
		patients: patientRepo,
		doctors:  doctorRepo,
		notifier: notifier,
	}
}

func (s *Service) SendMessage(ctx context.Context, senderUserID primitive.ObjectID, senderRole string, req SendMessageRequest) (*Message, error) {
	recipientID, err := primitive.ObjectIDFromHex(req.RecipientID)
	if err != nil {
		return nil, err
	}

	if senderUserID == recipientID {
		return nil, ErrConversationNotAllowed
	}

	recipient, err := s.users.GetByID(ctx, recipientID)
	if err != nil {
		return nil, err
	}

	if err := s.authorizeConversation(ctx, senderUserID, senderRole, recipientID, recipient.Role.String()); err != nil {
		return nil, err
	}

	message := &Message{
		ID:             primitive.NewObjectID(),
		ConversationID: ConversationID(senderUserID, recipientID),
		SenderID:       senderUserID,
		SenderRole:     senderRole,
		RecipientID:    recipientID,
		RecipientRole:  recipient.Role.String(),
		Content:        req.Content,
		CreatedAt:      time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, message); err != nil {
		return nil, err
	}

	s.notifyRecipient(ctx, recipientID, senderUserID, req.Content)

	return message, nil
}

func (s *Service) GetConversation(ctx context.Context, requesterUserID primitive.ObjectID, requesterRole string, otherUserID primitive.ObjectID, opts pagination.Options) ([]Message, int64, error) {
	if requesterUserID == otherUserID {
		return nil, 0, ErrConversationNotAllowed
	}

	otherUser, err := s.users.GetByID(ctx, otherUserID)
	if err != nil {
		return nil, 0, err
	}

	if err := s.authorizeConversation(ctx, requesterUserID, requesterRole, otherUserID, otherUser.Role.String()); err != nil {
		return nil, 0, err
	}

	return s.repo.ListByConversation(ctx, ConversationID(requesterUserID, otherUserID), opts)
}

func (s *Service) authorizeConversation(ctx context.Context, requesterUserID primitive.ObjectID, requesterRole string, otherUserID primitive.ObjectID, otherRole string) error {
	switch requesterRole {
	case users.RolePatient.String():
		if otherRole != users.RoleDoctor.String() {
			return ErrConversationNotAllowed
		}

		patient, err := s.patients.GetByUserID(ctx, requesterUserID)
		if err != nil {
			return err
		}

		doctorID, err := s.doctors.ResolveProfileIDByUserID(ctx, otherUserID)
		if err != nil {
			return err
		}

		linked, err := s.patients.HasDoctor(ctx, patient.ID, doctorID)
		if err != nil {
			return err
		}

		if !linked {
			return ErrConversationNotAllowed
		}

		return nil
	case users.RoleDoctor.String():
		if otherRole != users.RolePatient.String() {
			return ErrConversationNotAllowed
		}

		doctorID, err := s.doctors.ResolveProfileIDByUserID(ctx, requesterUserID)
		if err != nil {
			return err
		}

		patient, err := s.patients.GetByUserID(ctx, otherUserID)
		if err != nil {
			return err
		}

		linked, err := s.patients.HasDoctor(ctx, patient.ID, doctorID)
		if err != nil {
			return err
		}

		if !linked {
			return ErrConversationNotAllowed
		}

		return nil
	default:
		return ErrConversationNotAllowed
	}
}

func (s *Service) notifyRecipient(ctx context.Context, recipientUserID, senderUserID primitive.ObjectID, content string) {
	if s.notifier == nil {
		return
	}

	body := strings.TrimSpace(content)
	if len(body) > 120 {
		body = body[:117] + "..."
	}

	_ = s.notifier.SendToUser(ctx, recipientUserID, notifications.PushMessage{
		Title: "Nouveau message",
		Body:  body,
		Data: map[string]string{
			"type":              "chat_message",
			"sender_user_id":    senderUserID.Hex(),
			"recipient_user_id": recipientUserID.Hex(),
		},
	})
}
