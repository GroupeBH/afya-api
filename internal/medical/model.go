package medical

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Record struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PatientID        primitive.ObjectID `bson:"patient_id" json:"patient_id"`
	DoctorID         primitive.ObjectID `bson:"doctor_id" json:"doctor_id"`
	ConsultationDate time.Time          `bson:"consultation_date" json:"consultation_date"`
	Symptoms         []string           `bson:"symptoms,omitempty" json:"symptoms,omitempty"`
	Diagnosis        string             `bson:"diagnosis" json:"diagnosis"`
	Notes            string             `bson:"notes,omitempty" json:"notes,omitempty"`
	VitalSigns       map[string]string  `bson:"vital_signs,omitempty" json:"vital_signs,omitempty"`
	FollowUpDate     *time.Time         `bson:"follow_up_date,omitempty" json:"follow_up_date,omitempty"`
	CreatedAt        time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt        time.Time          `bson:"updated_at" json:"updated_at"`
}
