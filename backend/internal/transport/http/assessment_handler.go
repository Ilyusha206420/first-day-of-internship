package http

import (
	"errors"
	"net/http"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type AssessmentHandler struct {
	assessmentService *services.AssessmentService
	dialogService     *services.DialogService
	gameService       *services.GameService
	userRepo          GameUserRepository
}

func NewAssessmentHandler(
	assessmentService *services.AssessmentService,
	dialogService *services.DialogService,
	gameService *services.GameService,
	userRepo GameUserRepository,
) *AssessmentHandler {
	return &AssessmentHandler{
		assessmentService: assessmentService,
		dialogService:     dialogService,
		gameService:       gameService,
		userRepo:          userRepo,
	}
}

type assessmentTestSummary struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

type selectAssessmentRequest struct {
	TestID string `json:"test_id" binding:"required"`
}

type selectDiagnosisRequest struct {
	DiagnosisID string `json:"diagnosis_id" binding:"required"`
}

func (h *AssessmentHandler) List(c *gin.Context) {
	user, ok := findGameUser(c, h.userRepo)
	if !ok {
		return
	}
	if user.Role == domain.RoleReader {
		c.JSON(http.StatusForbidden, gin.H{"error": "Readers cannot run assessments"})
		return
	}
	if !h.gameService.CanRunAssessments(user.ID) {
		c.JSON(http.StatusConflict, gin.H{"error": "Assessments are not available at this stage"})
		return
	}

	complexID, exists := h.gameService.CurrentSymptomComplexID(user.ID)
	if !exists {
		c.JSON(http.StatusConflict, gin.H{"error": "Start a game before loading its assessments"})
		return
	}
	complex, err := h.assessmentService.List(c.Request.Context(), complexID)
	if errors.Is(err, services.ErrAssessmentComplexNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "No assessments are configured for this symptom complex"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load assessments"})
		return
	}
	if len(complex.Tests) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Assessment catalog is empty for this symptom complex"})
		return
	}

	tests := make([]assessmentTestSummary, 0, len(complex.Tests))
	for _, test := range complex.Tests {
		tests = append(tests, assessmentTestSummary{
			ID: test.ID, Title: test.Title, Category: test.Category, Description: test.Description,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"symptom_complex": gin.H{"id": complex.ID, "title": complex.Title},
		"tests":           tests,
	})
}

func (h *AssessmentHandler) Select(c *gin.Context) {
	user, ok := findGameUser(c, h.userRepo)
	if !ok {
		return
	}
	if user.Role == domain.RoleReader {
		c.JSON(http.StatusForbidden, gin.H{"error": "Readers cannot run assessments"})
		return
	}
	if !h.gameService.CanRunAssessments(user.ID) {
		c.JSON(http.StatusConflict, gin.H{"error": "Assessments are not available at this stage"})
		return
	}

	var request selectAssessmentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid test selection"})
		return
	}
	complexID, exists := h.dialogService.CurrentSymptomComplexID(user.ID)
	if !exists {
		c.JSON(http.StatusConflict, gin.H{"error": "No active game"})
		return
	}
	test, err := h.assessmentService.Find(c.Request.Context(), complexID, request.TestID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load assessment"})
		return
	}
	if test == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Test not found for this symptom complex"})
		return
	}
	record, err := h.dialogService.RecordTest(c.Request.Context(), user.ID, test)
	switch {
	case errors.Is(err, services.ErrNoActiveDialog):
		c.JSON(http.StatusConflict, gin.H{"error": "No active game"})
	case errors.Is(err, services.ErrTestAlreadyChosen):
		c.JSON(http.StatusConflict, gin.H{"error": "This test was already used in this game"})
	case errors.Is(err, services.ErrTestComplexMismatch):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Test does not match the current symptom complex"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save test result"})
	default:
		c.JSON(http.StatusCreated, gin.H{"test": record})
	}
}

func (h *AssessmentHandler) Diagnoses(c *gin.Context) {
	user, ok := findGameUser(c, h.userRepo)
	if !ok {
		return
	}
	if user.Role == domain.RoleReader {
		c.JSON(http.StatusForbidden, gin.H{"error": "Readers cannot play dialogs"})
		return
	}
	if !h.gameService.IsDiagnosisPhase(user.ID) {
		c.JSON(http.StatusConflict, gin.H{"error": "Diagnosis selection is not available at this stage"})
		return
	}
	ids, err := h.gameService.AvailableSymptomComplexIDs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load available diagnoses"})
		return
	}
	diagnoses := make([]gin.H, 0, len(ids))
	for _, id := range ids {
		complex, err := h.assessmentService.FindComplex(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load available diagnoses"})
			return
		}
		diagnoses = append(diagnoses, gin.H{"id": complex.ID, "title": complex.Title})
	}
	c.JSON(http.StatusOK, gin.H{"diagnoses": diagnoses})
}

func (h *AssessmentHandler) SelectDiagnosis(c *gin.Context) {
	user, ok := findGameUser(c, h.userRepo)
	if !ok {
		return
	}
	if user.Role == domain.RoleReader {
		c.JSON(http.StatusForbidden, gin.H{"error": "Readers cannot play dialogs"})
		return
	}
	if !h.gameService.IsDiagnosisPhase(user.ID) {
		c.JSON(http.StatusConflict, gin.H{"error": "Diagnosis selection is not available at this stage"})
		return
	}
	var request selectDiagnosisRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagnosis selection"})
		return
	}
	ids, err := h.gameService.AvailableSymptomComplexIDs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load available diagnoses"})
		return
	}
	available := false
	for _, id := range ids {
		if id == request.DiagnosisID {
			available = true
			break
		}
	}
	if !available {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Diagnosis is not available for this game"})
		return
	}
	if _, err := h.assessmentService.FindComplex(c.Request.Context(), request.DiagnosisID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load selected diagnosis"})
		return
	}
	if err := h.dialogService.SetDiagnosis(c.Request.Context(), user.ID, request.DiagnosisID); err != nil {
		switch {
		case errors.Is(err, services.ErrNoActiveDialog):
			c.JSON(http.StatusConflict, gin.H{"error": "No active game"})
		case errors.Is(err, services.ErrDiagnosisAlreadyChosen):
			c.JSON(http.StatusConflict, gin.H{"error": "Diagnosis was already selected"})
		case errors.Is(err, services.ErrInvalidDiagnosis):
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid diagnosis selection"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save diagnosis"})
		}
		return
	}
	if err := h.dialogService.Finish(c.Request.Context(), user.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not finish dialog history"})
		return
	}
	h.gameService.End(user.ID)
	c.JSON(http.StatusOK, gin.H{"status": "saved"})
}
