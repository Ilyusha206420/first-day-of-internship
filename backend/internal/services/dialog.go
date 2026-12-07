package services

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
)

var (
	ErrNoActiveDialog         = errors.New("no active dialog")
	ErrTestAlreadyChosen      = errors.New("test already chosen in this dialog")
	ErrTestComplexMismatch    = errors.New("test does not belong to this dialog symptom complex")
	ErrDiagnosisAlreadyChosen = errors.New("diagnosis already chosen in this dialog")
	ErrInvalidDiagnosis       = errors.New("invalid diagnosis")
)

type DialogRepository interface {
	CreateSession(ctx context.Context, userID int64, symptomComplexID string, startedAt time.Time) (int64, error)
	AddTurn(ctx context.Context, sessionID, step int64, playerText, npcText string) error
	AddTest(ctx context.Context, sessionID int64, test *domain.DialogTest) error
	SetDiagnosis(ctx context.Context, sessionID int64, diagnosisID string) error
	FinishSession(ctx context.Context, sessionID int64, endedAt time.Time) error
	FinishOpenSessions(ctx context.Context, endedAt time.Time) error
	List(ctx context.Context, userID, universityID int64, includeAll bool) ([]*domain.Dialog, error)
	Get(ctx context.Context, sessionID, userID, universityID int64, includeAll bool) (*domain.Dialog, error)
}

type activeDialog struct {
	id               int64
	step             int64
	symptomComplexID string
	selectedTests    map[string]struct{}
	diagnosisID      string
}

type DialogService struct {
	repo   DialogRepository
	mu     sync.Mutex
	active map[int64]activeDialog
}

func NewDialogService(repo DialogRepository) *DialogService {
	return &DialogService{
		repo:   repo,
		active: make(map[int64]activeDialog),
	}
}

func (s *DialogService) Start(ctx context.Context, userID int64, symptomComplexID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if symptomComplexID == "" {
		return ErrTestComplexMismatch
	}
	if previous, exists := s.active[userID]; exists {
		if err := s.repo.FinishSession(ctx, previous.id, time.Now().UTC()); err != nil {
			return err
		}
	}
	id, err := s.repo.CreateSession(ctx, userID, symptomComplexID, time.Now().UTC())
	if err != nil {
		return err
	}
	s.active[userID] = activeDialog{
		id: id, step: 1, symptomComplexID: symptomComplexID,
		selectedTests: make(map[string]struct{}),
	}
	return nil
}

func (s *DialogService) CurrentSymptomComplexID(userID int64) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dialog, exists := s.active[userID]
	return dialog.symptomComplexID, exists
}

func (s *DialogService) RecordTest(ctx context.Context, userID int64, test *domain.AssessmentTest) (*domain.DialogTest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	dialog, exists := s.active[userID]
	if !exists {
		return nil, ErrNoActiveDialog
	}
	if test == nil || test.ID == "" || len(test.Result) == 0 {
		return nil, errors.New("invalid assessment test")
	}
	if test.SymptomComplexID != dialog.symptomComplexID {
		return nil, ErrTestComplexMismatch
	}
	if _, exists := dialog.selectedTests[test.ID]; exists {
		return nil, ErrTestAlreadyChosen
	}

	record := &domain.DialogTest{
		ID: test.ID, SymptomComplexID: test.SymptomComplexID,
		Title: test.Title, Category: test.Category,
		Result: append([]byte(nil), test.Result...), SelectedAt: time.Now().UTC(),
	}
	if err := s.repo.AddTest(ctx, dialog.id, record); err != nil {
		return nil, err
	}
	dialog.selectedTests[test.ID] = struct{}{}
	s.active[userID] = dialog
	return record, nil
}

func (s *DialogService) RecordTurn(ctx context.Context, userID int64, playerText, npcText string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dialog, exists := s.active[userID]
	if !exists {
		return ErrNoActiveDialog
	}
	if err := s.repo.AddTurn(ctx, dialog.id, dialog.step, playerText, npcText); err != nil {
		return err
	}
	dialog.step += 2
	s.active[userID] = dialog
	return nil
}

func (s *DialogService) SetDiagnosis(ctx context.Context, userID int64, diagnosisID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dialog, exists := s.active[userID]
	if !exists {
		return ErrNoActiveDialog
	}
	if diagnosisID == "" {
		return ErrInvalidDiagnosis
	}
	if dialog.diagnosisID != "" {
		if dialog.diagnosisID == diagnosisID {
			return nil
		}
		return ErrDiagnosisAlreadyChosen
	}
	if err := s.repo.SetDiagnosis(ctx, dialog.id, diagnosisID); err != nil {
		return err
	}
	dialog.diagnosisID = diagnosisID
	s.active[userID] = dialog
	return nil
}

func (s *DialogService) Finish(ctx context.Context, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dialog, exists := s.active[userID]
	if !exists {
		return nil
	}
	if err := s.repo.FinishSession(ctx, dialog.id, time.Now().UTC()); err != nil {
		return err
	}
	delete(s.active, userID)
	return nil
}

func (s *DialogService) FinishOpenSessions(ctx context.Context) error {
	return s.repo.FinishOpenSessions(ctx, time.Now().UTC())
}

func (s *DialogService) List(ctx context.Context, userID, universityID int64, includeAll bool) ([]*domain.Dialog, error) {
	return s.repo.List(ctx, userID, universityID, includeAll)
}

func (s *DialogService) Get(ctx context.Context, sessionID, userID, universityID int64, includeAll bool) (*domain.Dialog, error) {
	return s.repo.Get(ctx, sessionID, userID, universityID, includeAll)
}
