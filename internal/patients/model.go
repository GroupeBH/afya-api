package patients

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type EmergencyContact struct {
	Name         string `bson:"name" json:"name"`
	Phone        string `bson:"phone" json:"phone"`
	Relationship string `bson:"relationship" json:"relationship"`
}

type Patient struct {
	ID                primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	UserID            primitive.ObjectID   `bson:"user_id" json:"user_id"`
	FirstName         string               `bson:"first_name" json:"first_name"`
	LastName          string               `bson:"last_name" json:"last_name"`
	DateOfBirth       time.Time            `bson:"date_of_birth" json:"date_of_birth"`
	Gender            string               `bson:"gender" json:"gender"`
	BloodType         string               `bson:"blood_type,omitempty" json:"blood_type,omitempty"`
	Allergies         []string             `bson:"allergies,omitempty" json:"allergies,omitempty"`
	ChronicConditions []string             `bson:"chronic_conditions,omitempty" json:"chronic_conditions,omitempty"`
	DoctorIDs         []primitive.ObjectID `bson:"doctor_ids,omitempty" json:"doctor_ids,omitempty"`
	EmergencyContact  EmergencyContact     `bson:"emergency_contact,omitempty" json:"emergency_contact,omitempty"`
	CreatedAt         time.Time            `bson:"created_at" json:"created_at"`
	UpdatedAt         time.Time            `bson:"updated_at" json:"updated_at"`
}
