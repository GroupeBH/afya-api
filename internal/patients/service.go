package patients

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/afya/afya-api/internal/users"
	rediskeys "github.com/afya/afya-api/pkg/cache"
	"github.com/afya/afya-api/pkg/timeutil"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	ErrPatientAccessDenied = errors.New("patient access denied")
	ErrInvalidPatientRole  = errors.New("only patient users can create patient profiles")
)

type CreateProfileRequest struct {
	FirstName         string           `json:"first_name" binding:"required,min=2,max=50"`
	LastName          string           `json:"last_name" binding:"required,min=2,max=50"`
	DateOfBirth       string           `json:"date_of_birth" binding:"required"`
	Gender            string           `json:"gender" binding:"required,oneof=male female other MALE FEMALE OTHER"`
	BloodType         string           `json:"blood_type"`
	Allergies         []string         `json:"allergies"`
	ChronicConditions []string         `json:"chronic_conditions"`
	EmergencyContact  EmergencyContact `json:"emergency_contact"`
}

type userReader interface {
	GetByID(ctx context.Context, id primitive.ObjectID) (*users.User, error)
}

type doctorLinker interface {
	ResolveProfileIDByUserID(ctx context.Context, userID primitive.ObjectID) (primitive.ObjectID, error)
	AddPatient(ctx context.Context, doctorID, patientID primitive.ObjectID) error
}

type Service struct {
	repo       *Repository
	users      userReader
	doctors    doctorLinker
	redis      *redis.Client
	patientTTL time.Duration
}

func NewService(repo *Repository, userRepo userReader, doctors doctorLinker, redis *redis.Client, patientTTL time.Duration) *Service {
	return &Service{
		repo:       repo,
		users:      userRepo,
		doctors:    doctors,
		redis:      redis,
		patientTTL: patientTTL,
	}
}

func (s *Service) CreateProfile(ctx context.Context, userID primitive.ObjectID, req CreateProfileRequest) (*Patient, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.Role != users.RolePatient {
		return nil, ErrInvalidPatientRole
	}

	if _, err := s.repo.GetByUserID(ctx, userID); err == nil {
		return nil, ErrProfileExists
	} else if !errors.Is(err, ErrPatientNotFound) {
		return nil, err
	}

	dateOfBirth, err := timeutil.ParseDate(req.DateOfBirth)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	patient := &Patient{
		ID:                primitive.NewObjectID(),
		UserID:            userID,
		FirstName:         req.FirstName,
		LastName:          req.LastName,
		DateOfBirth:       dateOfBirth,
		Gender:            req.Gender,
		BloodType:         req.BloodType,
		Allergies:         req.Allergies,
		ChronicConditions: req.ChronicConditions,
		EmergencyContact:  req.EmergencyContact,
		DoctorIDs:         []primitive.ObjectID{},
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.Create(ctx, patient); err != nil {
		return nil, err
	}

	s.cachePatient(ctx, patient)

	return patient, nil
}

func (s *Service) GetMine(ctx context.Context, userID primitive.ObjectID) (*Patient, error) {
	if patient, err := s.loadCachedPatient(ctx, rediskeys.PatientByUserKey(userID.Hex())); err == nil {
		return patient, nil
	}

	patient, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	s.cachePatient(ctx, patient)

	return patient, nil
}

func (s *Service) GetByID(ctx context.Context, patientID primitive.ObjectID) (*Patient, error) {
	if patient, err := s.loadCachedPatient(ctx, rediskeys.PatientKey(patientID.Hex())); err == nil {
		return patient, nil
	}

	patient, err := s.repo.GetByID(ctx, patientID)
	if err != nil {
		return nil, err
	}

	s.cachePatient(ctx, patient)

	return patient, nil
}

func (s *Service) GetAccessiblePatient(ctx context.Context, actorUserID primitive.ObjectID, actorRole string, patientID primitive.ObjectID) (*Patient, error) {
	switch actorRole {
	case users.RolePatient.String():
		patient, err := s.GetMine(ctx, actorUserID)
		if err != nil {
			return nil, err
		}

		if patient.ID != patientID {
			return nil, ErrPatientAccessDenied
		}

		return patient, nil
	case users.RoleDoctor.String():
		doctorID, err := s.doctors.ResolveProfileIDByUserID(ctx, actorUserID)
		if err != nil {
			return nil, err
		}

		linked, err := s.repo.HasDoctor(ctx, patientID, doctorID)
		if err != nil {
			return nil, err
		}

		if !linked {
			return nil, ErrPatientAccessDenied
		}

		return s.GetByID(ctx, patientID)
	default:
		return nil, ErrPatientAccessDenied
	}
}

func (s *Service) LinkDoctor(ctx context.Context, patientID, doctorUserID primitive.ObjectID) (*Patient, error) {
	doctorID, err := s.doctors.ResolveProfileIDByUserID(ctx, doctorUserID)
	if err != nil {
		return nil, err
	}

	if err := s.repo.LinkDoctor(ctx, patientID, doctorID); err != nil {
		return nil, err
	}

	if err := s.doctors.AddPatient(ctx, doctorID, patientID); err != nil {
		return nil, err
	}

	s.invalidatePatientCache(ctx, patientID)

	return s.GetByID(ctx, patientID)
}

func (s *Service) cachePatient(ctx context.Context, patient *Patient) {
	if s.redis == nil || patient == nil {
		return
	}

	payload, err := json.Marshal(patient)
	if err != nil {
		return
	}

	_ = s.redis.Set(ctx, rediskeys.PatientKey(patient.ID.Hex()), payload, s.patientTTL).Err()
	_ = s.redis.Set(ctx, rediskeys.PatientByUserKey(patient.UserID.Hex()), payload, s.patientTTL).Err()
}

func (s *Service) loadCachedPatient(ctx context.Context, key string) (*Patient, error) {
	if s.redis == nil {
		return nil, errors.New("cache unavailable")
	}

	payload, err := s.redis.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}

	var patient Patient
	if err := json.Unmarshal(payload, &patient); err != nil {
		return nil, err
	}

	return &patient, nil
}

func (s *Service) invalidatePatientCache(ctx context.Context, patientID primitive.ObjectID) {
	if s.redis == nil {
		return
	}

	patient, err := s.repo.GetByID(ctx, patientID)
	if err != nil {
		_ = s.redis.Del(ctx, rediskeys.PatientKey(patientID.Hex())).Err()
		return
	}

	_ = s.redis.Del(ctx, rediskeys.PatientKey(patientID.Hex()), rediskeys.PatientByUserKey(patient.UserID.Hex())).Err()
}
