package prescriptions

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Medication struct {
	Name         string `bson:"name" json:"name"`
	Dosage       string `bson:"dosage" json:"dosage"`
	Frequency    string `bson:"frequency" json:"frequency"`
	DurationDays int    `bson:"duration_days" json:"duration_days"`
	Instructions string `bson:"instructions,omitempty" json:"instructions,omitempty"`
}

type Reminder struct {
	MedicationName string    `bson:"medication_name" json:"medication_name"`
	RemindAt       time.Time `bson:"remind_at" json:"remind_at"`
	Message        string    `bson:"message,omitempty" json:"message,omitempty"`
}

type Prescription struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PatientID   primitive.ObjectID `bson:"patient_id" json:"patient_id"`
	DoctorID    primitive.ObjectID `bson:"doctor_id" json:"doctor_id"`
	Medications []Medication       `bson:"medications" json:"medications"`
	Reminders   []Reminder         `bson:"reminders,omitempty" json:"reminders,omitempty"`
	Notes       string             `bson:"notes,omitempty" json:"notes,omitempty"`
	StartsAt    *time.Time         `bson:"starts_at,omitempty" json:"starts_at,omitempty"`
	EndsAt      *time.Time         `bson:"ends_at,omitempty" json:"ends_at,omitempty"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
}
