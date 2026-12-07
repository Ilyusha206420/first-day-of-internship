package sqlite_repo

import (
	"context"
	"strings"
	"testing"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/security"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func TestUserEmailIsEncryptedAndSearchable(t *testing.T) {
	db, err := sqlx.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		public_id TEXT,
		name TEXT,
		pass TEXT
	)`); err != nil {
		t.Fatal(err)
	}
	if err := MigrateUserSchema(db); err != nil {
		t.Fatal(err)
	}

	email := "person@example.com"
	emailCipher, err := security.NewEmailCipher("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	dataCipher, err := security.NewPersonalDataCipher("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	repo := NewUserRepository(db, emailCipher, dataCipher)
	universityRepo := NewUniversityRepository(db, dataCipher)
	university := &domain.University{Name: "Example University"}
	if err := universityRepo.Add(context.Background(), university); err != nil {
		t.Fatal(err)
	}
	user := &domain.User{
		Name: "person", Email: email, FullName: "Person Example", Course: 2,
		UniversityID: university.ID, Role: domain.RolePlayer, PasswordHash: "password-hash",
	}
	if err := repo.Add(context.Background(), user); err != nil {
		t.Fatal(err)
	}
	if user.PublicID.String() == "00000000-0000-0000-0000-000000000000" {
		t.Fatal("repository must populate the public ID used by login sessions")
	}

	var stored struct {
		Email    string `db:"email_encrypted"`
		FullName string `db:"full_name_encrypted"`
		Course   string `db:"course_encrypted"`
	}
	if err := db.Get(&stored, `SELECT email_encrypted, full_name_encrypted, course_encrypted FROM users WHERE id = ?`, user.ID); err != nil {
		t.Fatal(err)
	}
	for _, value := range []struct {
		field string
		value string
	}{
		{field: "email", value: stored.Email},
		{field: "full name", value: stored.FullName},
		{field: "course", value: stored.Course},
	} {
		if strings.Contains(value.value, email) || strings.Contains(value.value, user.FullName) || value.value == "2" {
			t.Fatalf("database must not store %s in plaintext", value.field)
		}
	}

	found, err := repo.FindByEmail(context.Background(), emailCipher.LookupHash(email))
	if err != nil {
		t.Fatal(err)
	}
	if found == nil || found.Email != email || found.FullName != user.FullName ||
		found.Course != user.Course || found.UniversityID != university.ID || found.Role != domain.RolePlayer {
		t.Fatalf("found user profile = %v, want encrypted profile restored", found)
	}
}
