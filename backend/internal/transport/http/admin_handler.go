package http

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"uuid"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/security"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type AdminUserRepository interface {
	GameUserRepository
	SetRole(ctx context.Context, userID int64, role string) error
}

type AdminUniversityRepository interface {
	Add(ctx context.Context, university *domain.University) error
	FindByID(ctx context.Context, id int64) (*domain.University, error)
	FindByHash(ctx context.Context, hash string) (*domain.University, error)
	List(ctx context.Context) ([]*domain.University, error)
}

type AdminHandler struct {
	authService    *services.AuthService
	userRepo       AdminUserRepository
	universityRepo AdminUniversityRepository
	dataCipher     *security.PersonalDataCipher
}

func NewAdminHandler(
	authService *services.AuthService,
	userRepo AdminUserRepository,
	universityRepo AdminUniversityRepository,
	dataCipher *security.PersonalDataCipher,
) *AdminHandler {
	return &AdminHandler{
		authService:    authService,
		userRepo:       userRepo,
		universityRepo: universityRepo,
		dataCipher:     dataCipher,
	}
}

type createManagedUserRequest struct {
	Email        string `json:"email" binding:"required"`
	Password     string `json:"password" binding:"required"`
	Role         string `json:"role" binding:"required"`
	FullName     string `json:"full_name" binding:"required"`
	Course       int    `json:"course" binding:"required"`
	UniversityID int64  `json:"university_id" binding:"required"`
}

type createUniversityRequest struct {
	Name string `json:"name" binding:"required"`
}

func (h *AdminHandler) CreateUser(c *gin.Context) {
	if _, ok := h.requireAdmin(c); !ok {
		return
	}
	var request createManagedUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	if request.Role != domain.RoleReader && request.Role != domain.RolePlayer {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Role must be reader or player"})
		return
	}
	university, err := h.universityRepo.FindByID(c.Request.Context(), request.UniversityID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load university"})
		return
	}
	if university == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "University not found"})
		return
	}

	err = h.authService.Register(
		c.Request.Context(),
		"",
		request.Email,
		request.Password,
		request.Role,
		request.FullName,
		request.Course,
		request.UniversityID,
	)
	switch {
	case errors.Is(err, services.InvalidEmail):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid email address"})
	case errors.Is(err, services.EmailAlreadyUsed):
		c.JSON(http.StatusConflict, gin.H{"error": "Email is already registered"})
	case errors.Is(err, domain.IncorrectPassLen):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password must be between 8 and 64 characters"})
	case errors.Is(err, services.InvalidUserDetails):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user details"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create user"})
	default:
		c.JSON(http.StatusCreated, gin.H{"status": "created"})
	}
}

func (h *AdminHandler) CreateUniversity(c *gin.Context) {
	if _, ok := h.requireAdmin(c); !ok {
		return
	}
	var request createUniversityRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > 256 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "University name must be between 1 and 256 characters"})
		return
	}
	hash := h.dataCipher.UniversityLookupHash(strings.ToLower(name))
	existing, err := h.universityRepo.FindByHash(c.Request.Context(), hash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not check university"})
		return
	}
	if existing != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "University already exists"})
		return
	}

	university := &domain.University{Name: name}
	if err := h.universityRepo.Add(c.Request.Context(), university); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create university"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": university.ID, "name": name})
}

func (h *AdminHandler) ListUniversities(c *gin.Context) {
	if _, ok := h.requireAdmin(c); !ok {
		return
	}
	universities, err := h.universityRepo.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load universities"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"universities": universities})
}

func (h *AdminHandler) Me(c *gin.Context) {
	user, ok := h.currentUser(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"public_id":     user.PublicID,
		"role":          user.Role,
		"full_name":     user.FullName,
		"course":        user.Course,
		"university_id": user.UniversityID,
	})
}

func (h *AdminHandler) requireAdmin(c *gin.Context) (*domain.User, bool) {
	user, ok := h.currentUser(c)
	if !ok {
		return nil, false
	}
	if user.Role != domain.RoleAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
		return nil, false
	}
	return user, true
}

func (h *AdminHandler) currentUser(c *gin.Context) (*domain.User, bool) {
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
