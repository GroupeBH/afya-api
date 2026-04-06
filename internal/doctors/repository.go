package doctors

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

const collectionName = "doctors"

var (
	ErrDoctorNotFound = errors.New("doctor not found")
	ErrProfileExists  = errors.New("doctor profile already exists")
)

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

func (r *Repository) Create(ctx context.Context, doctor *Doctor) error {
	if _, err := r.collection.InsertOne(ctx, doctor); err != nil {
		if isDuplicateKey(err) {
			return ErrProfileExists
		}

		return fmt.Errorf("insert doctor: %w", err)
	}

	return nil
}

func (r *Repository) GetByID(ctx context.Context, id primitive.ObjectID) (*Doctor, error) {
	var doctor Doctor
	if err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&doctor); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrDoctorNotFound
		}

		return nil, fmt.Errorf("find doctor by id: %w", err)
	}

	return &doctor, nil
}

func (r *Repository) GetByUserID(ctx context.Context, userID primitive.ObjectID) (*Doctor, error) {
	var doctor Doctor
	if err := r.collection.FindOne(ctx, bson.M{"user_id": userID}).Decode(&doctor); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrDoctorNotFound
		}

		return nil, fmt.Errorf("find doctor by user id: %w", err)
	}

	return &doctor, nil
}

func (r *Repository) ResolveProfileIDByUserID(ctx context.Context, userID primitive.ObjectID) (primitive.ObjectID, error) {
	doctor, err := r.GetByUserID(ctx, userID)
	if err != nil {
		return primitive.NilObjectID, err
	}

	return doctor.ID, nil
}

func (r *Repository) AddPatient(ctx context.Context, doctorID, patientID primitive.ObjectID) error {
	result, err := r.collection.UpdateByID(ctx, doctorID, bson.M{
		"$addToSet": bson.M{"patient_ids": patientID},
		"$set":      bson.M{"updated_at": time.Now().UTC()},
	})
	if err != nil {
		return fmt.Errorf("add patient to doctor: %w", err)
	}

	if result.MatchedCount == 0 {
		return ErrDoctorNotFound
	}

	return nil
}

func (r *Repository) ensureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "user_id", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "license_number", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	}

	if _, err := r.collection.Indexes().CreateMany(ctx, indexes); err != nil {
		return fmt.Errorf("create doctor indexes: %w", err)
	}

	return nil
}

func isDuplicateKey(err error) bool {
	var writeErr mongo.WriteException
	if errors.As(err, &writeErr) {
		for _, item := range writeErr.WriteErrors {
			if item.Code == 11000 {
				return true
			}
		}
	}

	return false
}
