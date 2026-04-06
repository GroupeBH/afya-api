package prescriptions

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

const collectionName = "prescriptions"

var ErrPrescriptionNotFound = errors.New("prescription not found")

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

func (r *Repository) Create(ctx context.Context, prescription *Prescription) error {
	if _, err := r.collection.InsertOne(ctx, prescription); err != nil {
		return fmt.Errorf("insert prescription: %w", err)
	}

	return nil
}

func (r *Repository) GetByID(ctx context.Context, id primitive.ObjectID) (*Prescription, error) {
	var prescription Prescription
	if err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&prescription); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrPrescriptionNotFound
		}

		return nil, fmt.Errorf("find prescription: %w", err)
	}

	return &prescription, nil
}

func (r *Repository) AddReminders(ctx context.Context, prescriptionID primitive.ObjectID, reminders []Reminder) error {
	result, err := r.collection.UpdateByID(ctx, prescriptionID, bson.M{
		"$push": bson.M{
			"reminders": bson.M{
				"$each": reminders,
			},
		},
		"$set": bson.M{
			"updated_at": time.Now().UTC(),
		},
	})
	if err != nil {
		return fmt.Errorf("add reminders: %w", err)
	}

	if result.MatchedCount == 0 {
		return ErrPrescriptionNotFound
	}

	return nil
}

func (r *Repository) ListByPatient(ctx context.Context, patientID primitive.ObjectID, opts pagination.Options) ([]Prescription, int64, error) {
	filter := bson.M{"patient_id": patientID}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("count prescriptions: %w", err)
	}

	cursor, err := r.collection.Find(ctx, filter, options.Find().
		SetSkip(opts.Skip).
		SetLimit(opts.Limit).
		SetSort(bson.D{{Key: "created_at", Value: -1}}))
	if err != nil {
		return nil, 0, fmt.Errorf("list prescriptions: %w", err)
	}
	defer cursor.Close(ctx)

	var prescriptions []Prescription
	if err := cursor.All(ctx, &prescriptions); err != nil {
		return nil, 0, fmt.Errorf("decode prescriptions: %w", err)
	}

	return prescriptions, total, nil
}

func (r *Repository) ensureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "patient_id", Value: 1}, {Key: "created_at", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "doctor_id", Value: 1}},
		},
	}

	if _, err := r.collection.Indexes().CreateMany(ctx, indexes); err != nil {
		return fmt.Errorf("create prescription indexes: %w", err)
	}

	return nil
}
