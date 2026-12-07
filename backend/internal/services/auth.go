package services

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"uuid"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/security"
)

var (
	InvalidCredentials = errors.New("invalid email or password")
	InvalidEmail       = errors.New("invalid email address")
	EmailAlreadyUsed   = errors.New("email is already registered")
	InvalidUserDetails = errors.New("invalid user details")
)

type AuthUserRepository interface {
	FindByName(ctx context.Context, username string) (*domain.User, error)
	FindByEmail(ctx context.Context, emailHash string) (*domain.User, error)
	Add(ctx context.Context, user *domain.User) error
}

type AuthService struct {
	userRepo    AuthUserRepository
	emailCipher *security.EmailCipher
}

func NewAuthService(userRepo AuthUserRepository, emailCipher *security.EmailCipher) *AuthService {
	return &AuthService{userRepo: userRepo, emailCipher: emailCipher}
}

func (as *AuthService) AuthWithLoginPassword(ctx context.Context, identifier string, password string) (*domain.User, error) {
	if strings.Contains(identifier, "@") {
		return as.AuthWithEmailPassword(ctx, identifier, password)
	}
	u, err := as.userRepo.FindByName(ctx, identifier)
	if err != nil {
		return nil, err
	}
	return as.validatePassword(u, password)
}

func (as *AuthService) AuthWithEmailPassword(ctx context.Context, email, password string) (*domain.User, error) {
	normalized, err := normalizeEmail(email)
	if err != nil {
		return nil, InvalidCredentials
	}
	u, err := as.userRepo.FindByEmail(ctx, as.emailCipher.LookupHash(normalized))
	if err != nil {
		return nil, err
	}
	return as.validatePassword(u, password)
}

func (as *AuthService) Register(
	ctx context.Context,
	name, email, password, role, fullName string,
	course int,
	universityID int64,
) error {
	normalized, err := normalizeEmail(email)
	if err != nil {
		return err
	}
	if role != domain.RolePlayer && role != domain.RoleReader {
		return InvalidUserDetails
	}
	fullName = strings.TrimSpace(fullName)
	if fullName == "" || course <= 0 || universityID <= 0 {
		return InvalidUserDetails
	}
	if name == "" {
		name = uuid.New().String()
	}
	existing, err := as.userRepo.FindByEmail(ctx, as.emailCipher.LookupHash(normalized))
	if err != nil {
		return err
	}
	if existing != nil {
		return EmailAlreadyUsed
	}

	user, err := domain.NewUser(name, password)
	if err != nil {
		return err
	}
	user.Email = normalized
	user.FullName = fullName
	user.Course = course
	user.UniversityID = universityID
	user.Role = role
	return as.userRepo.Add(ctx, user)
}

func (as *AuthService) validatePassword(user *domain.User, password string) (*domain.User, error) {
	u := user
	if u == nil {
		return nil, InvalidCredentials
	}

	valid, err := u.ValidatePassword(password)
	if err != nil {
		return nil, err
	}
	if !valid {
		return nil, InvalidCredentials
	}

	return u, nil
}

func normalizeEmail(email string) (string, error) {
	email = strings.TrimSpace(email)
	if len(email) == 0 || len(email) > 254 {
		return "", InvalidEmail
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", InvalidEmail
	}
	return strings.ToLower(email), nil
}
