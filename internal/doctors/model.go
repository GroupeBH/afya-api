package doctors

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Doctor struct {
	ID                primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	UserID            primitive.ObjectID   `bson:"user_id" json:"user_id"`
	FirstName         string               `bson:"first_name" json:"first_name"`
	LastName          string               `bson:"last_name" json:"last_name"`
	Specialty         string               `bson:"specialty" json:"specialty"`
	LicenseNumber     string               `bson:"license_number" json:"license_number"`
	Hospital          string               `bson:"hospital" json:"hospital"`
	YearsOfExperience int                  `bson:"years_of_experience" json:"years_of_experience"`
	PatientIDs        []primitive.ObjectID `bson:"patient_ids,omitempty" json:"patient_ids,omitempty"`
	CreatedAt         time.Time            `bson:"created_at" json:"created_at"`
	UpdatedAt         time.Time            `bson:"updated_at" json:"updated_at"`
}
