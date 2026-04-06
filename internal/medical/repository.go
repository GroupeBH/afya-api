package medical

import (
	"context"
	"fmt"
	"time"

	"github.com/afya/afya-api/pkg/pagination"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const collectionName = "medical_records"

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

func (r *Repository) Create(ctx context.Context, record *Record) error {
	if _, err := r.collection.InsertOne(ctx, record); err != nil {
		return fmt.Errorf("insert medical record: %w", err)
	}

	return nil
}

func (r *Repository) ListByPatient(ctx context.Context, patientID primitive.ObjectID, opts pagination.Options) ([]Record, int64, error) {
	filter := bson.M{"patient_id": patientID}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("count medical records: %w", err)
	}

	cursor, err := r.collection.Find(ctx, filter, options.Find().
		SetSkip(opts.Skip).
		SetLimit(opts.Limit).
		SetSort(bson.D{{Key: "consultation_date", Value: -1}}))
	if err != nil {
		return nil, 0, fmt.Errorf("list medical records: %w", err)
	}
	defer cursor.Close(ctx)

	var records []Record
	if err := cursor.All(ctx, &records); err != nil {
		return nil, 0, fmt.Errorf("decode medical records: %w", err)
	}

	return records, total, nil
}

func (r *Repository) ensureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "patient_id", Value: 1}, {Key: "consultation_date", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "doctor_id", Value: 1}},
		},
	}

	if _, err := r.collection.Indexes().CreateMany(ctx, indexes); err != nil {
		return fmt.Errorf("create medical record indexes: %w", err)
	}

	return nil
}
