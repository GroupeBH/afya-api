package patients

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/afya/afya-api/pkg/pagination"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const collectionName = "patients"

var (
	ErrPatientNotFound = errors.New("patient not found")
	ErrProfileExists   = errors.New("patient profile already exists")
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

func (r *Repository) Create(ctx context.Context, patient *Patient) error {
	if _, err := r.collection.InsertOne(ctx, patient); err != nil {
		if isDuplicateKey(err) {
			return ErrProfileExists
		}

		return fmt.Errorf("insert patient: %w", err)
	}

	return nil
}

func (r *Repository) GetByID(ctx context.Context, id primitive.ObjectID) (*Patient, error) {
	var patient Patient
	if err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&patient); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrPatientNotFound
		}

		return nil, fmt.Errorf("find patient by id: %w", err)
	}

	return &patient, nil
}

func (r *Repository) GetByUserID(ctx context.Context, userID primitive.ObjectID) (*Patient, error) {
	var patient Patient
	if err := r.collection.FindOne(ctx, bson.M{"user_id": userID}).Decode(&patient); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrPatientNotFound
		}

		return nil, fmt.Errorf("find patient by user id: %w", err)
	}

	return &patient, nil
}

func (r *Repository) LinkDoctor(ctx context.Context, patientID, doctorID primitive.ObjectID) error {
	result, err := r.collection.UpdateByID(ctx, patientID, bson.M{
		"$addToSet": bson.M{"doctor_ids": doctorID},
		"$set":      bson.M{"updated_at": time.Now().UTC()},
	})
	if err != nil {
		return fmt.Errorf("link patient to doctor: %w", err)
	}

	if result.MatchedCount == 0 {
		return ErrPatientNotFound
	}

	return nil
}

func (r *Repository) HasDoctor(ctx context.Context, patientID, doctorID primitive.ObjectID) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{
		"_id":        patientID,
		"doctor_ids": doctorID,
	})
	if err != nil {
		return false, fmt.Errorf("check patient doctor link: %w", err)
	}

	return count > 0, nil
}

func (r *Repository) ListByDoctor(ctx context.Context, doctorID primitive.ObjectID, opts pagination.Options) ([]Patient, int64, error) {
	filter := bson.M{"doctor_ids": doctorID}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("count doctor patients: %w", err)
	}

	cursor, err := r.collection.Find(ctx, filter, options.Find().
		SetSkip(opts.Skip).
		SetLimit(opts.Limit).
		SetSort(bson.D{{Key: "updated_at", Value: -1}}))
	if err != nil {
		return nil, 0, fmt.Errorf("list doctor patients: %w", err)
	}
	defer cursor.Close(ctx)

	var items []Patient
	if err := cursor.All(ctx, &items); err != nil {
		return nil, 0, fmt.Errorf("decode doctor patients: %w", err)
	}

	return items, total, nil
}

func (r *Repository) ensureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "user_id", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "doctor_ids", Value: 1}},
		},
	}

	if _, err := r.collection.Indexes().CreateMany(ctx, indexes); err != nil {
		return fmt.Errorf("create patient indexes: %w", err)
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
