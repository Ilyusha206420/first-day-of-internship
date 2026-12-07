package services

import (
	"context"
	"errors"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
)

var ErrAssessmentComplexNotFound = errors.New("assessment complex not found")

type AssessmentRepository interface {
	FindComplex(ctx context.Context, id string) (*domain.SymptomComplex, error)
	List(ctx context.Context, complexID string) ([]*domain.AssessmentTest, error)
	Find(ctx context.Context, complexID, testID string) (*domain.AssessmentTest, error)
}

type AssessmentService struct {
	repo AssessmentRepository
}

func NewAssessmentService(repo AssessmentRepository) *AssessmentService {
	return &AssessmentService{repo: repo}
}

func (s *AssessmentService) List(ctx context.Context, complexID string) (*domain.SymptomComplex, error) {
	complex, err := s.repo.FindComplex(ctx, complexID)
	if err != nil {
		return nil, err
	}
	if complex == nil {
		return nil, ErrAssessmentComplexNotFound
	}
	tests, err := s.repo.List(ctx, complexID)
	if err != nil {
		return nil, err
	}
	complex.Tests = make([]domain.AssessmentTest, len(tests))
	for i, test := range tests {
		complex.Tests[i] = *test
	}
	return complex, nil
}

func (s *AssessmentService) Find(ctx context.Context, complexID, testID string) (*domain.AssessmentTest, error) {
	return s.repo.Find(ctx, complexID, testID)
}

func (s *AssessmentService) FindComplex(ctx context.Context, complexID string) (*domain.SymptomComplex, error) {
	complex, err := s.repo.FindComplex(ctx, complexID)
	if err != nil {
		return nil, err
	}
	if complex == nil {
		return nil, ErrAssessmentComplexNotFound
	}
	return complex, nil
}
