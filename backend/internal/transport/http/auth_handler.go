package http

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/services"
	"github.com/gin-gonic/gin"
)

const (
	accessCookieName  = "access_token"
	refreshCookieName = "refresh_token"
)

type SignupUniversityRepository interface {
	FindByID(ctx context.Context, id int64) (*domain.University, error)
	List(ctx context.Context) ([]*domain.University, error)
}

type AuthHandler struct {
	authService    *services.AuthService
	sessionService *services.SessionService
	universityRepo SignupUniversityRepository
	accessTTL      time.Duration
	refreshTTL     time.Duration
	secureCookie   bool
}

func NewAuthHandler(
	authService *services.AuthService,
	sessionService *services.SessionService,
	universityRepo SignupUniversityRepository,
	accessTTL time.Duration,
	refreshTTL time.Duration,
	secureCookie bool,
) *AuthHandler {
	return &AuthHandler{
		authService:    authService,
		sessionService: sessionService,
		universityRepo: universityRepo,
		accessTTL:      accessTTL,
		refreshTTL:     refreshTTL,
		secureCookie:   secureCookie,
	}
}

type loginRequest struct {
	Username   string `json:"username"`
	Email      string `json:"email"`
	Identifier string `json:"identifier"`
	Password   string `json:"password" binding:"required"`
}

type registerRequest struct {
	Email        string `json:"email" binding:"required"`
	Password     string `json:"password" binding:"required"`
	FullName     string `json:"full_name" binding:"required"`
	Course       int    `json:"course" binding:"required"`
	UniversityID int64  `json:"university_id" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var r loginRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}
	providedIdentifiers := 0
	for _, value := range []string{r.Email, r.Identifier, r.Username} {
		if value != "" {
			providedIdentifiers++
		}
	}
	if providedIdentifiers != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Provide exactly one email or username"})
		return
	}
	identifier := r.Identifier
	if identifier == "" {
		identifier = r.Username
	}

	ctx := c.Request.Context()

	var user *domain.User
	var err error
	if r.Email != "" {
		user, err = h.authService.AuthWithEmailPassword(ctx, r.Email, r.Password)
	} else {
		user, err = h.authService.AuthWithLoginPassword(ctx, identifier, r.Password)
	}
	if err != nil {
		if errors.Is(err, services.InvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid email or password",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unexcepted Internal error",
		})
		return
	}

	tokens, err := h.sessionService.CreateSession(ctx, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unexcepted internal error",
		})
		return
	}

	h.setTokenCookies(c, tokens.AccessToken, tokens.RefreshToken)
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var r registerRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	university, err := h.universityRepo.FindByID(c.Request.Context(), r.UniversityID)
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
		r.Email,
		r.Password,
		domain.RolePlayer,
		r.FullName,
		r.Course,
		r.UniversityID,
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unexpected internal error"})
	default:
		c.JSON(http.StatusCreated, gin.H{"status": "registered"})
	}
}

func (h *AuthHandler) PublicUniversities(c *gin.Context) {
	universities, err := h.universityRepo.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not load universities"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"universities": universities})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	rawRefresh, err := c.Cookie(refreshCookieName)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Missing refresh token",
		})
		return
	}

	newAccess, err := h.sessionService.RefreshAccessToken(c.Request.Context(), rawRefresh)
	if err != nil {
		h.clearTokenCookies(c)
		c.JSON(http.StatusUnauthorized, gin.H{
			"errir": "Invalid or expired session",
		})
		return
	}

	h.setAccessCookie(c, newAccess)
	c.JSON(http.StatusOK, gin.H{
		"status": "refreshed",
	})
}

func (h *AuthHandler) setTokenCookies(c *gin.Context, accessToken string, refreshToken string) {
	h.setAccessCookie(c, accessToken)

	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(refreshCookieName, refreshToken, int(h.refreshTTL.Seconds()), "/", "", h.secureCookie, true)

}

func (h *AuthHandler) Logout(c *gin.Context) {
	if rawRefresh, err := c.Cookie(refreshCookieName); err == nil {
		_ = h.sessionService.RevokeSession(c.Request.Context(), rawRefresh)
	}

	h.clearTokenCookies(c)
	c.JSON(http.StatusOK, gin.H{
		"status": "logged out",
	})
}

func (h *AuthHandler) setAccessCookie(c *gin.Context, accessToken string) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(accessCookieName, accessToken, int(h.accessTTL.Seconds()), "/", "", h.secureCookie, true)
}

func (h *AuthHandler) clearTokenCookies(c *gin.Context) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(accessCookieName, "", -1, "/", "", h.secureCookie, true)
	c.SetCookie(refreshCookieName, "", -1, "/", "", h.secureCookie, true)
}
