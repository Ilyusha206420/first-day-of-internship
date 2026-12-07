package http

import (
	"net/http"
	"strconv"
	"uuid"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type DialogHistoryHandler struct {
	dialogService *services.DialogService
	userRepo      GameUserRepository
}

func NewDialogHistoryHandler(
	dialogService *services.DialogService,
	userRepo GameUserRepository,
) *DialogHistoryHandler {
	return &DialogHistoryHandler{dialogService: dialogService, userRepo: userRepo}
}

func (h *DialogHistoryHandler) List(c *gin.Context) {
	user, ok := h.historyUser(c)
	if !ok {
		return
	}
	includeAll, universityID, ok := historyScope(c, user)
	if !ok {
		return
	}

	dialogs, err := h.dialogService.List(c.Request.Context(), user.ID, universityID, includeAll)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load dialog history"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"dialogs": dialogs})
}

func (h *DialogHistoryHandler) Get(c *gin.Context) {
	user, ok := h.historyUser(c)
	if !ok {
		return
	}
	includeAll, universityID, ok := historyScope(c, user)
	if !ok {
		return
	}
	dialogID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || dialogID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid dialog ID"})
		return
	}

	dialog, err := h.dialogService.Get(c.Request.Context(), dialogID, user.ID, universityID, includeAll)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load dialog"})
		return
	}
	if dialog == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Dialog not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"dialog": dialog})
}

func (h *DialogHistoryHandler) historyUser(c *gin.Context) (*domain.User, bool) {
	publicIDValue, exists := c.Get("userPublicID")
	publicID, valid := publicIDValue.(uuid.UUID)
	if !exists || !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return nil, false
	}
	user, err := h.userRepo.FindByPublicID(c.Request.Context(), publicID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load user"})
		return nil, false
	}
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return nil, false
	}
	return user, true
}

func historyScope(c *gin.Context, user *domain.User) (includeAll bool, universityID int64, ok bool) {
	switch user.Role {
	case domain.RoleAdmin:
		return true, 0, true
	case domain.RoleReader:
		if user.UniversityID <= 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": "Reader has no university access"})
			return false, 0, false
		}
		return false, user.UniversityID, true
	default:
		return false, 0, true
	}
}
