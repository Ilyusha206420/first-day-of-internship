package http

import (
	"context"
	"errors"
	"net/http"
	"uuid"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type GameUserRepository interface {
	FindByPublicID(ctx context.Context, publicID uuid.UUID) (*domain.User, error)
}

type GameHandler struct {
	gameService   *services.GameService
	dialogService *services.DialogService
	userRepo      GameUserRepository
}

func NewGameHandler(
	gameService *services.GameService,
	dialogService *services.DialogService,
	userRepo GameUserRepository,
) *GameHandler {
	return &GameHandler{
		gameService:   gameService,
		dialogService: dialogService,
		userRepo:      userRepo,
	}
}

type nodeResponse struct {
	ID      int64  `json:"id"`
	Method  string `json:"method"`
	Content string `json:"content,omitempty"`
}

type moveRequest struct {
	Choice int64 `json:"choice" binding:"required"`
}

func (h *GameHandler) Start(c *gin.Context) {
	user, ok := h.findUser(c)
	if !ok {
		return
	}
	if user.Role == domain.RoleReader {
		c.JSON(http.StatusForbidden, gin.H{"error": "Readers cannot play dialogs"})
		return
	}

	if err := h.gameService.Start(user); err != nil {
		h.writeGameError(c, err)
		return
	}
	symptomComplexID, ok := h.gameService.CurrentSymptomComplexID(user.ID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Game has no symptom complex"})
		return
	}
	if err := h.dialogService.Start(c.Request.Context(), user.ID, symptomComplexID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not start dialog history"})
		return
	}

	moves, err := h.gameService.AvailableMoves(user.ID)
	if err != nil {
		h.writeGameError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  "started",
		"nodes":   nodeResponses(moves),
		"choices": nodeResponses(moves),
		"phase":   "dialog",
	})
}

func (h *GameHandler) Move(c *gin.Context) {
	user, ok := h.findUser(c)
	if !ok {
		return
	}
	if user.Role == domain.RoleReader {
		c.JSON(http.StatusForbidden, gin.H{"error": "Readers cannot play dialogs"})
		return
	}

	var request moveRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	turn, err := h.gameService.PlayerMoveTurn(user.ID, request.Choice)
	if err != nil {
		h.writeGameError(c, err)
		return
	}
	if err := h.dialogService.RecordTurn(c.Request.Context(), user.ID, nodeContent(turn.Choice), nodeContent(turn.Response)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save dialog turn"})
		return
	}

	choices, err := h.gameService.AvailableMoves(user.ID)
	if err != nil {
		h.writeGameError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "moved",
		"nodes":    nodeResponses([]*domain.Node{turn.Response}),
		"choices":  nodeResponses(choices),
		"finished": len(choices) == 0,
		"phase":    h.phase(user.ID),
	})
}

func (h *GameHandler) StartEnding(c *gin.Context) {
	user, ok := h.findUser(c)
	if !ok {
		return
	}
	if user.Role == domain.RoleReader {
		c.JSON(http.StatusForbidden, gin.H{"error": "Readers cannot play dialogs"})
		return
	}
	choices, err := h.gameService.StartEnding(user.ID)
	if err != nil {
		h.writeGameError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  "ending",
		"nodes":   nodeResponses(choices),
		"choices": nodeResponses(choices),
		"phase":   "ending",
	})
}

func (h *GameHandler) findUser(c *gin.Context) (*domain.User, bool) {
	return findGameUser(c, h.userRepo)
}

func findGameUser(c *gin.Context, userRepo GameUserRepository) (*domain.User, bool) {
	publicID, exists := c.Get("userPublicID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return nil, false
	}

	publicIDValue, valid := publicID.(uuid.UUID)
	if !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return nil, false
	}
	user, err := userRepo.FindByPublicID(c.Request.Context(), publicIDValue)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unexpected internal error"})
		return nil, false
	}
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return nil, false
	}
	return user, true
}

func (h *GameHandler) writeGameError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrGameNotStarted):
		c.JSON(http.StatusConflict, gin.H{"error": "Game is not started"})
	case errors.Is(err, services.ErrScenarioNotFinished):
		c.JSON(http.StatusConflict, gin.H{"error": "The assessment phase is not complete"})
	case errors.Is(err, services.ErrInvalidChoice):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid player choice"})
	case errors.Is(err, services.ErrStartNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Start node is not found"})
	case errors.Is(err, services.ErrNoResponse):
		c.JSON(http.StatusConflict, gin.H{"error": "Player choice has no response"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unexpected internal error"})
	}
}

func (h *GameHandler) phase(userID int64) string {
	if h.gameService.CanRunAssessments(userID) {
		return "tests"
	}
	if h.gameService.IsDiagnosisPhase(userID) {
		return "diagnosis"
	}
	if h.gameService.IsEndingPhase(userID) {
		return "ending"
	}
	return "dialog"
}

func nodeContent(node *domain.Node) string {
	if node == nil || node.Cont == nil {
		return ""
	}
	return node.Cont.Data
}

func nodeResponses(nodes []*domain.Node) []nodeResponse {
	result := make([]nodeResponse, 0, len(nodes))
	for _, node := range nodes {
		if node == nil {
			continue
		}
		result = append(result, nodeResponse{
			ID: node.ID, Method: node.Method, Content: nodeContent(node),
		})
	}
	return result
}
