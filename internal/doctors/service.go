package doctors

import (
	"context"
	"errors"
	"time"

	"github.com/afya/afya-api/internal/patients"
	"github.com/afya/afya-api/internal/users"
	"github.com/afya/afya-api/pkg/pagination"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ErrInvalidDoctorRole = errors.New("only doctor users can create doctor profiles")

type CreateProfileRequest struct {
	FirstName         string `json:"first_name" binding:"required,min=2,max=50"`
	LastName          string `json:"last_name" binding:"required,min=2,max=50"`
	Specialty         string `json:"specialty" binding:"required,min=2,max=80"`
	LicenseNumber     string `json:"license_number" binding:"required,min=5,max=50"`
	Hospital          string `json:"hospital" binding:"required,min=2,max=120"`
	YearsOfExperience int    `json:"years_of_experience" binding:"required,min=0,max=60"`
}

type userReader interface {
	GetByID(ctx context.Context, id primitive.ObjectID) (*users.User, error)
}

type patientLister interface {
	ListByDoctor(ctx context.Context, doctorID primitive.ObjectID, opts pagination.Options) ([]patients.Patient, int64, error)
}

type Service struct {
	repo     *Repository
	users    userReader
	patients patientLister
}

func NewService(repo *Repository, userRepo userReader, patientRepo patientLister) *Service {
	return &Service{
		repo:     repo,
		users:    userRepo,
		patients: patientRepo,
	}
}

func (s *Service) CreateProfile(ctx context.Context, userID primitive.ObjectID, req CreateProfileRequest) (*Doctor, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.Role != users.RoleDoctor {
		return nil, ErrInvalidDoctorRole
	}

	if _, err := s.repo.GetByUserID(ctx, userID); err == nil {
		return nil, ErrProfileExists
	} else if !errors.Is(err, ErrDoctorNotFound) {
		return nil, err
	}

	now := time.Now().UTC()
	doctor := &Doctor{
		ID:                primitive.NewObjectID(),
		UserID:            userID,
		FirstName:         req.FirstName,
		LastName:          req.LastName,
		Specialty:         req.Specialty,
		LicenseNumber:     req.LicenseNumber,
		Hospital:          req.Hospital,
		YearsOfExperience: req.YearsOfExperience,
		PatientIDs:        []primitive.ObjectID{},
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.Create(ctx, doctor); err != nil {
		return nil, err
	}

	return doctor, nil
}

func (s *Service) GetMine(ctx context.Context, userID primitive.ObjectID) (*Doctor, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *Service) ListPatients(ctx context.Context, userID primitive.ObjectID, opts pagination.Options) ([]patients.Patient, int64, error) {
	doctorID, err := s.repo.ResolveProfileIDByUserID(ctx, userID)
	if err != nil {
		return nil, 0, err
	}

	return s.patients.ListByDoctor(ctx, doctorID, opts)
}
