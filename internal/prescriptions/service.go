package prescriptions

import (
	"context"
	"errors"
	"time"

	"github.com/afya/afya-api/internal/notifications"
	"github.com/afya/afya-api/internal/patients"
	"github.com/afya/afya-api/internal/users"
	"github.com/afya/afya-api/pkg/pagination"
	"github.com/afya/afya-api/pkg/timeutil"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ErrPrescriptionAccessDenied = errors.New("prescription access denied")

type MedicationInput struct {
	Name         string `json:"name" binding:"required,min=2,max=120"`
	Dosage       string `json:"dosage" binding:"required,min=1,max=80"`
	Frequency    string `json:"frequency" binding:"required,min=1,max=80"`
	DurationDays int    `json:"duration_days" binding:"required,min=1,max=365"`
	Instructions string `json:"instructions"`
}

type ReminderInput struct {
	MedicationName string `json:"medication_name" binding:"required,min=2,max=120"`
	RemindAt       string `json:"remind_at" binding:"required"`
	Message        string `json:"message"`
}

type AddPrescriptionRequest struct {
	PatientID   string            `json:"patient_id" binding:"required"`
	Medications []MedicationInput `json:"medications" binding:"required,min=1"`
	Reminders   []ReminderInput   `json:"reminders"`
	Notes       string            `json:"notes"`
	StartsAt    string            `json:"starts_at"`
	EndsAt      string            `json:"ends_at"`
}

type ScheduleRemindersRequest struct {
	Reminders []ReminderInput `json:"reminders" binding:"required,min=1"`
}

type patientAccess interface {
	GetByID(ctx context.Context, id primitive.ObjectID) (*patients.Patient, error)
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
	patients patientAccess
	doctors  doctorResolver
	notifier notifier
}

func NewService(repo *Repository, patientRepo patientAccess, doctorRepo doctorResolver, notifier notifier) *Service {
	return &Service{
		repo:     repo,
		patients: patientRepo,
		doctors:  doctorRepo,
		notifier: notifier,
	}
}

func (s *Service) AddPrescription(ctx context.Context, doctorUserID primitive.ObjectID, req AddPrescriptionRequest) (*Prescription, error) {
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
		return nil, ErrPrescriptionAccessDenied
	}

	startsAt, err := timeutil.ParseOptionalRFC3339(req.StartsAt)
	if err != nil {
		return nil, err
	}

	endsAt, err := timeutil.ParseOptionalRFC3339(req.EndsAt)
	if err != nil {
		return nil, err
	}

	medications := make([]Medication, 0, len(req.Medications))
	for _, medication := range req.Medications {
		medications = append(medications, Medication{
			Name:         medication.Name,
			Dosage:       medication.Dosage,
			Frequency:    medication.Frequency,
			DurationDays: medication.DurationDays,
			Instructions: medication.Instructions,
		})
	}

	reminders, err := buildReminders(req.Reminders)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	prescription := &Prescription{
		ID:          primitive.NewObjectID(),
		PatientID:   patientID,
		DoctorID:    doctorID,
		Medications: medications,
		Reminders:   reminders,
		Notes:       req.Notes,
		StartsAt:    startsAt,
		EndsAt:      endsAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, prescription); err != nil {
		return nil, err
	}

	s.notifyPrescriptionCreated(ctx, patientID)

	return prescription, nil
}

func (s *Service) ScheduleReminders(ctx context.Context, doctorUserID, prescriptionID primitive.ObjectID, req ScheduleRemindersRequest) (*Prescription, error) {
	prescription, err := s.repo.GetByID(ctx, prescriptionID)
	if err != nil {
		return nil, err
	}

	doctorID, err := s.doctors.ResolveProfileIDByUserID(ctx, doctorUserID)
	if err != nil {
		return nil, err
	}

	if prescription.DoctorID != doctorID {
		return nil, ErrPrescriptionAccessDenied
	}

	reminders, err := buildReminders(req.Reminders)
	if err != nil {
		return nil, err
	}

	if err := s.repo.AddReminders(ctx, prescriptionID, reminders); err != nil {
		return nil, err
	}

	prescription.Reminders = append(prescription.Reminders, reminders...)
	prescription.UpdatedAt = time.Now().UTC()
	s.notifyPrescriptionUpdated(ctx, prescription.PatientID)

	return prescription, nil
}

func (s *Service) ListByPatient(ctx context.Context, requesterUserID primitive.ObjectID, requesterRole string, patientID primitive.ObjectID, opts pagination.Options) ([]Prescription, int64, error) {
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
			return ErrPrescriptionAccessDenied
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
			return ErrPrescriptionAccessDenied
		}

		return nil
	default:
		return ErrPrescriptionAccessDenied
	}
}

func (s *Service) notifyPrescriptionCreated(ctx context.Context, patientID primitive.ObjectID) {
	if s.notifier == nil {
		return
	}

	patient, err := s.patients.GetByID(ctx, patientID)
	if err != nil {
		return
	}

	_ = s.notifier.SendToUser(ctx, patient.UserID, notifications.PushMessage{
		Title: "Nouvelle prescription",
		Body:  "Une nouvelle prescription a ete ajoutee a votre dossier.",
		Data: map[string]string{
			"type":       "prescription_created",
			"patient_id": patientID.Hex(),
		},
	})
}

func (s *Service) notifyPrescriptionUpdated(ctx context.Context, patientID primitive.ObjectID) {
	if s.notifier == nil {
		return
	}

	patient, err := s.patients.GetByID(ctx, patientID)
	if err != nil {
		return
	}

	_ = s.notifier.SendToUser(ctx, patient.UserID, notifications.PushMessage{
		Title: "Rappels de medicaments",
		Body:  "Vos rappels de prise de medicaments ont ete mis a jour.",
		Data: map[string]string{
			"type":       "prescription_reminders_updated",
			"patient_id": patientID.Hex(),
		},
	})
}

func buildReminders(inputs []ReminderInput) ([]Reminder, error) {
	if len(inputs) == 0 {
		return nil, nil
	}

	reminders := make([]Reminder, 0, len(inputs))
	for _, item := range inputs {
		remindAt, err := timeutil.ParseRFC3339(item.RemindAt)
		if err != nil {
			return nil, err
		}

		reminders = append(reminders, Reminder{
			MedicationName: item.MedicationName,
			RemindAt:       remindAt,
			Message:        item.Message,
		})
	}

	return reminders, nil
}
