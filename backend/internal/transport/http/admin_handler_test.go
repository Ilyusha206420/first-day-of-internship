package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/security"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type adminTestUserRepository struct {
	cipher *security.EmailCipher
	users  map[uuid.UUID]*domain.User
	emails map[string]*domain.User
}

func (r *adminTestUserRepository) FindByName(_ context.Context, name string) (*domain.User, error) {
	for _, user := range r.users {
		if user.Name == name {
			return user, nil
		}
	}
	return nil, nil
}

func (r *adminTestUserRepository) FindByEmail(_ context.Context, hash string) (*domain.User, error) {
	return r.emails[hash], nil
}

func (r *adminTestUserRepository) Add(_ context.Context, user *domain.User) error {
	user.PublicID = uuid.New()
	r.users[user.PublicID] = user
	r.emails[r.cipher.LookupHash(user.Email)] = user
	return nil
}

func (r *adminTestUserRepository) FindByPublicID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	return r.users[id], nil
}

func (r *adminTestUserRepository) SetRole(_ context.Context, userID int64, role string) error {
	for _, user := range r.users {
		if user.ID == userID {
			user.Role = role
		}
	}
	return nil
}

type adminTestUniversityRepository struct {
	university *domain.University
}

func (r *adminTestUniversityRepository) Add(_ context.Context, university *domain.University) error {
	r.university = university
	university.ID = 1
	return nil
}

func (r *adminTestUniversityRepository) FindByID(_ context.Context, id int64) (*domain.University, error) {
	if id != 1 || r.university == nil {
		return nil, nil
	}
	return r.university, nil
}

func (r *adminTestUniversityRepository) FindByHash(context.Context, string) (*domain.University, error) {
	return nil, nil
}

func (r *adminTestUniversityRepository) List(context.Context) ([]*domain.University, error) {
	if r.university == nil {
		return nil, nil
	}
	return []*domain.University{r.university}, nil
}

func TestOnlyAdminsCanCreatePrivilegedUsers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	emailCipher, err := security.NewEmailCipher("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	dataCipher, err := security.NewPersonalDataCipher("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	repo := &adminTestUserRepository{
		cipher: emailCipher,
		users:  make(map[uuid.UUID]*domain.User),
		emails: make(map[string]*domain.User),
	}
	readerID := uuid.New()
	adminID := uuid.New()
	repo.users[readerID] = &domain.User{PublicID: readerID, Role: domain.RoleReader}
	repo.users[adminID] = &domain.User{PublicID: adminID, Role: domain.RoleAdmin}
	universities := &adminTestUniversityRepository{
		university: &domain.University{ID: 1, Name: "University"},
	}
	handler := NewAdminHandler(services.NewAuthService(repo, emailCipher), repo, universities, dataCipher)

	requestBody := `{"email":"new-reader@example.com","password":"password123","role":"reader","full_name":"New Reader","course":2,"university_id":1}`
	for _, testCase := range []struct {
		name       string
		publicID   uuid.UUID
		wantStatus int
	}{
		{name: "reader is denied", publicID: readerID, wantStatus: http.StatusForbidden},
		{name: "admin can create reader", publicID: adminID, wantStatus: http.StatusCreated},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			router := gin.New()
			router.POST("/api/admin/users", func(c *gin.Context) {
				c.Set("userPublicID", testCase.publicID)
				c.Next()
			}, handler.CreateUser)
			request := httptest.NewRequest(http.MethodPost, "/api/admin/users", strings.NewReader(requestBody))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != testCase.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, testCase.wantStatus, response.Body)
			}
		})
	}

	createdUser := repo.emails[emailCipher.LookupHash("new-reader@example.com")]
	if createdUser == nil || createdUser.Role != domain.RoleReader {
		t.Fatalf("created user = %#v, want reader role", createdUser)
	}
}
