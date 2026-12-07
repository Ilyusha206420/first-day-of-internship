package services

import (
	"context"
	"testing"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/security"
)

type memoryAuthUserRepository struct {
	cipher *security.EmailCipher
	users  map[string]*domain.User
}

func (r *memoryAuthUserRepository) FindByName(_ context.Context, name string) (*domain.User, error) {
	for _, user := range r.users {
		if user.Name == name {
			return user, nil
		}
	}
	return nil, nil
}

func (r *memoryAuthUserRepository) FindByEmail(_ context.Context, emailHash string) (*domain.User, error) {
	return r.users[emailHash], nil
}

func (r *memoryAuthUserRepository) Add(_ context.Context, user *domain.User) error {
	r.users[r.cipher.LookupHash(user.Email)] = user
	return nil
}

func TestRegisterAndLoginWithEmail(t *testing.T) {
	emailCipher, err := security.NewEmailCipher("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	repo := &memoryAuthUserRepository{
		cipher: emailCipher,
		users:  make(map[string]*domain.User),
	}
	service := NewAuthService(repo, emailCipher)

	if err := service.Register(context.Background(), "", " Person@Example.com ", "password123",
		domain.RolePlayer, "Person Example", 2, 1); err != nil {
		t.Fatal(err)
	}

	user, err := service.AuthWithEmailPassword(context.Background(), "person@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if user.Email != "person@example.com" || user.Name == "" || user.Name == user.Email {
		t.Fatalf("registered user email/name = %q/%q", user.Email, user.Name)
	}

	if err := service.Register(context.Background(), "", "PERSON@example.com", "password123",
		domain.RolePlayer, "Person Example", 2, 1); err != EmailAlreadyUsed {
		t.Fatalf("duplicate registration error = %v, want %v", err, EmailAlreadyUsed)
	}
}

func TestRegisterRejectsInvalidEmail(t *testing.T) {
	emailCipher, err := security.NewEmailCipher("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	service := NewAuthService(&memoryAuthUserRepository{
		cipher: emailCipher,
		users:  make(map[string]*domain.User),
	}, emailCipher)

	if err := service.Register(context.Background(), "person", "not-an-email", "password123",
		domain.RolePlayer, "Person Example", 2, 1); err != InvalidEmail {
		t.Fatalf("registration error = %v, want %v", err, InvalidEmail)
	}
}
