package services

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
)

type dialogServiceRepositoryStub struct {
	addedTests int
	diagnosis  string
}

func (r *dialogServiceRepositoryStub) CreateSession(context.Context, int64, string, time.Time) (int64, error) {
	return 1, nil
}

func (r *dialogServiceRepositoryStub) AddTurn(context.Context, int64, int64, string, string) error {
	return nil
}

func (r *dialogServiceRepositoryStub) AddTest(context.Context, int64, *domain.DialogTest) error {
	r.addedTests++
	return nil
}

func (r *dialogServiceRepositoryStub) SetDiagnosis(_ context.Context, _ int64, diagnosisID string) error {
	r.diagnosis = diagnosisID
	return nil
}

func (r *dialogServiceRepositoryStub) FinishSession(context.Context, int64, time.Time) error {
	return nil
}

func TestDialogDiagnosisCanBeSelectedOnlyOnce(t *testing.T) {
	repo := &dialogServiceRepositoryStub{}
	service := NewDialogService(repo)
	if err := service.Start(context.Background(), 7, "complex-a"); err != nil {
		t.Fatal(err)
	}
	if err := service.SetDiagnosis(context.Background(), 7, "complex-b"); err != nil {
		t.Fatal(err)
	}
	if err := service.SetDiagnosis(context.Background(), 7, "complex-b"); err != nil {
		t.Fatalf("repeating the same diagnosis should allow completion retry: %v", err)
	}
	if err := service.SetDiagnosis(context.Background(), 7, "complex-a"); err != ErrDiagnosisAlreadyChosen {
		t.Fatalf("duplicate diagnosis error = %v, want %v", err, ErrDiagnosisAlreadyChosen)
	}
	if repo.diagnosis != "complex-b" {
		t.Fatalf("persisted diagnosis = %q, want complex-b", repo.diagnosis)
	}
}
func (r *dialogServiceRepositoryStub) FinishOpenSessions(context.Context, time.Time) error {
	return nil
}
func (r *dialogServiceRepositoryStub) List(context.Context, int64, int64, bool) ([]*domain.Dialog, error) {
	return nil, nil
}
func (r *dialogServiceRepositoryStub) Get(context.Context, int64, int64, int64, bool) (*domain.Dialog, error) {
	return nil, nil
}

func TestDialogTestCanBeSelectedOnlyOnceForMatchingComplex(t *testing.T) {
	repo := &dialogServiceRepositoryStub{}
	service := NewDialogService(repo)
	if err := service.Start(context.Background(), 7, "complex-a"); err != nil {
		t.Fatal(err)
	}

	test := &domain.AssessmentTest{
		ID: "mmpi", SymptomComplexID: "complex-a", Title: "MMPI",
		Result: json.RawMessage(`{"profile":[50,70]}`),
	}
	if _, err := service.RecordTest(context.Background(), 7, test); err != nil {
		t.Fatal(err)
	}
	if _, err := service.RecordTest(context.Background(), 7, test); err != ErrTestAlreadyChosen {
		t.Fatalf("duplicate selection error = %v, want %v", err, ErrTestAlreadyChosen)
	}

	otherTest := *test
	otherTest.ID = "other"
	otherTest.SymptomComplexID = "complex-b"
	if _, err := service.RecordTest(context.Background(), 7, &otherTest); err != ErrTestComplexMismatch {
		t.Fatalf("wrong complex error = %v, want %v", err, ErrTestComplexMismatch)
	}
	if repo.addedTests != 1 {
		t.Fatalf("persisted test count = %d, want 1", repo.addedTests)
	}
}
