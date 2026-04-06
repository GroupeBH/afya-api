package medical

import (
	"context"
	"errors"
	"time"

	"github.com/afya/afya-api/internal/patients"
	"github.com/afya/afya-api/internal/users"
	"github.com/afya/afya-api/pkg/pagination"
	"github.com/afya/afya-api/pkg/timeutil"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ErrMedicalAccessDenied = errors.New("medical record access denied")

type AddConsultationRequest struct {
	PatientID        string            `json:"patient_id" binding:"required"`
	ConsultationDate string            `json:"consultation_date"`
	Symptoms         []string          `json:"symptoms"`
	Diagnosis        string            `json:"diagnosis" binding:"required,min=3,max=500"`
	Notes            string            `json:"notes"`
	VitalSigns       map[string]string `json:"vital_signs"`
	FollowUpDate     string            `json:"follow_up_date"`
}

type patientAccess interface {
	GetByUserID(ctx context.Context, userID primitive.ObjectID) (*patients.Patient, error)
	HasDoctor(ctx context.Context, patientID, doctorID primitive.ObjectID) (bool, error)
}

type doctorResolver interface {
	ResolveProfileIDByUserID(ctx context.Context, userID primitive.ObjectID) (primitive.ObjectID, error)
}

type Service struct {
	repo     *Repository
	patients patientAccess
	doctors  doctorResolver
}

func NewService(repo *Repository, patientRepo patientAccess, doctorRepo doctorResolver) *Service {
	return &Service{
		repo:     repo,
		patients: patientRepo,
		doctors:  doctorRepo,
	}
}

func (s *Service) AddConsultation(ctx context.Context, doctorUserID primitive.ObjectID, req AddConsultationRequest) (*Record, error) {
	patientID, err := primitive.ObjectIDFromHex(req.PatientID)
	if err != nil {
		return nil, err
	}

	doctorID, err := s.doctors.ResolveProfileIDByUserID(ctx, doctorUserID)
	if err != nil {
		return nil, err
	}

	linked, err := s.patients.HasDoctor(ctx, patientID, doctorID)
	if err != nil {
		return nil, err
	}

	if !linked {
		return nil, ErrMedicalAccessDenied
	}

	consultationDate := time.Now().UTC()
	if req.ConsultationDate != "" {
		consultationDate, err = timeutil.ParseRFC3339(req.ConsultationDate)
		if err != nil {
			return nil, err
		}
	}

	followUpDate, err := timeutil.ParseOptionalDate(req.FollowUpDate)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	record := &Record{
		ID:               primitive.NewObjectID(),
		PatientID:        patientID,
		DoctorID:         doctorID,
		ConsultationDate: consultationDate,
		Symptoms:         req.Symptoms,
		Diagnosis:        req.Diagnosis,
		Notes:            req.Notes,
		VitalSigns:       req.VitalSigns,
		FollowUpDate:     followUpDate,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.repo.Create(ctx, record); err != nil {
		return nil, err
	}

	return record, nil
}

func (s *Service) ListPatientRecords(ctx context.Context, requesterUserID primitive.ObjectID, requesterRole string, patientID primitive.ObjectID, opts pagination.Options) ([]Record, int64, error) {
	if err := s.authorizePatientAccess(ctx, requesterUserID, requesterRole, patientID); err != nil {
		return nil, 0, err
	}

	return s.repo.ListByPatient(ctx, patientID, opts)
}

func (s *Service) authorizePatientAccess(ctx context.Context, requesterUserID primitive.ObjectID, requesterRole string, patientID primitive.ObjectID) error {
	switch requesterRole {
	case users.RolePatient.String():
		patient, err := s.patients.GetByUserID(ctx, requesterUserID)
		if err != nil {
			return err
		}

		if patient.ID != patientID {
			return ErrMedicalAccessDenied
		}

		return nil
	case users.RoleDoctor.String():
		doctorID, err := s.doctors.ResolveProfileIDByUserID(ctx, requesterUserID)
		if err != nil {
			return err
		}

		linked, err := s.patients.HasDoctor(ctx, patientID, doctorID)
		if err != nil {
			return err
		}

		if !linked {
			return ErrMedicalAccessDenied
		}

		return nil
	default:
		return ErrMedicalAccessDenied
	}
}
