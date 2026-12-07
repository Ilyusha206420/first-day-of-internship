package pgsql_repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"uuid"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/repository/rows"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/security"
	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	db          *sqlx.DB
	emailCipher *security.EmailCipher
	dataCipher  *security.PersonalDataCipher
}

func NewUserRepository(db *sqlx.DB, emailCipher *security.EmailCipher, dataCipher *security.PersonalDataCipher) *UserRepository {
	return &UserRepository{db: db, emailCipher: emailCipher, dataCipher: dataCipher}
}

func MigrateUserSchema(db *sqlx.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS universities (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			name_encrypted TEXT NOT NULL,
			name_hash TEXT NOT NULL UNIQUE
		)`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS email_encrypted TEXT`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS email_hash TEXT`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS full_name_encrypted TEXT`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS course_encrypted TEXT`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS university_id BIGINT REFERENCES universities (id)`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'player'`,
		`ALTER TABLE IF EXISTS nodes ADD COLUMN IF NOT EXISTS symptom_complex_id TEXT NOT NULL DEFAULT ''`,
		`CREATE UNIQUE INDEX IF NOT EXISTS users_email_hash_unique ON users (email_hash) WHERE email_hash IS NOT NULL`,
		`CREATE TABLE IF NOT EXISTS dialog_sessions (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			symptom_complex_id TEXT NOT NULL DEFAULT '',
			diagnosis_id TEXT,
			started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			ended_at TIMESTAMPTZ
		)`,
		`ALTER TABLE dialog_sessions ADD COLUMN IF NOT EXISTS symptom_complex_id TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE dialog_sessions ADD COLUMN IF NOT EXISTS diagnosis_id TEXT`,
		`CREATE TABLE IF NOT EXISTS dialog_messages (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			session_id BIGINT NOT NULL REFERENCES dialog_sessions (id) ON DELETE CASCADE,
			step BIGINT NOT NULL,
			speaker TEXT NOT NULL,
			content_encrypted TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (session_id, step)
		)`,
		`CREATE INDEX IF NOT EXISTS dialog_sessions_user_started ON dialog_sessions (user_id, started_at DESC)`,
		`CREATE INDEX IF NOT EXISTS dialog_messages_session_step ON dialog_messages (session_id, step)`,
		`CREATE TABLE IF NOT EXISTS assessment_complexes (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS assessment_tests (
			symptom_complex_id TEXT NOT NULL,
			id TEXT NOT NULL,
			sort_order INTEGER NOT NULL,
			title TEXT NOT NULL,
			category TEXT NOT NULL,
			description TEXT NOT NULL,
			result_json TEXT NOT NULL,
			PRIMARY KEY (symptom_complex_id, id),
			FOREIGN KEY (symptom_complex_id) REFERENCES assessment_complexes (id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS dialog_tests (
			session_id BIGINT NOT NULL REFERENCES dialog_sessions (id) ON DELETE CASCADE,
			test_id TEXT NOT NULL,
			symptom_complex_id TEXT NOT NULL,
			title TEXT NOT NULL,
			category TEXT NOT NULL,
			result_encrypted TEXT NOT NULL,
			selected_at TIMESTAMPTZ NOT NULL,
			PRIMARY KEY (session_id, test_id)
		)`,
		`CREATE INDEX IF NOT EXISTS dialog_tests_session_selected ON dialog_tests (session_id, selected_at)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			return fmt.Errorf("migrate users email fields: %w", err)
		}
	}
	return nil
}

func (ur *UserRepository) Add(ctx context.Context, user *domain.User) error {
	var encryptedEmail, emailHash any
	var err error
	if user.Email != "" {
		encrypted, err := ur.emailCipher.Encrypt(user.Email)
		if err != nil {
			return err
		}
		encryptedEmail = encrypted
		emailHash = ur.emailCipher.LookupHash(user.Email)
	}
	var encryptedName, encryptedCourse, universityID any
	if user.FullName != "" {
		encryptedName, err = ur.dataCipher.Encrypt("full_name", user.FullName)
		if err != nil {
			return err
		}
	}
	if user.Course > 0 {
		encryptedCourse, err = ur.dataCipher.Encrypt("course", strconv.Itoa(user.Course))
		if err != nil {
			return err
		}
	}
	if user.UniversityID > 0 {
		universityID = user.UniversityID
	}
	if user.Role == "" {
		user.Role = domain.RolePlayer
	}
	query := `
		INSERT INTO users (
			name, pass, email_encrypted, email_hash,
			full_name_encrypted, course_encrypted, university_id, role
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, public_id`

	return ur.db.QueryRowxContext(ctx, query, user.Name, user.PasswordHash, encryptedEmail, emailHash,
		encryptedName, encryptedCourse, universityID, user.Role).Scan(&user.ID, &user.PublicID)
}

func (ur *UserRepository) SetRole(ctx context.Context, userID int64, role string) error {
	_, err := ur.db.ExecContext(ctx, `UPDATE users SET role = $1 WHERE id = $2`, role, userID)
	return err
}

func (ur *UserRepository) FindByID(ctx context.Context, user_id int64) (*domain.User, error) {
	var urow rows.UserRow
	query := `SELECT id, public_id, name, pass, email_encrypted, full_name_encrypted, course_encrypted, university_id, role FROM users WHERE id = $1`

	err := ur.db.GetContext(ctx, &urow, query, user_id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return ur.toDomainUser(&urow)
}

func (ur *UserRepository) FindByName(ctx context.Context, name string) (*domain.User, error) {
	var urow rows.UserRow
	query := `SELECT id, public_id, name, pass, email_encrypted, full_name_encrypted, course_encrypted, university_id, role FROM users WHERE name = $1`

	err := ur.db.GetContext(ctx, &urow, query, name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return ur.toDomainUser(&urow)
}

func (ur *UserRepository) FindByEmail(ctx context.Context, emailHash string) (*domain.User, error) {
	var urow rows.UserRow
	query := `SELECT id, public_id, name, pass, email_encrypted, full_name_encrypted, course_encrypted, university_id, role FROM users WHERE email_hash = $1`
	err := ur.db.GetContext(ctx, &urow, query, emailHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return ur.toDomainUser(&urow)
}

func (ur *UserRepository) FindByPublicID(ctx context.Context, publicID uuid.UUID) (*domain.User, error) {
	var urow rows.UserRow
	query := `SELECT id, public_id, name, pass, email_encrypted, full_name_encrypted, course_encrypted, university_id, role FROM users WHERE public_id = $1`

	err := ur.db.GetContext(ctx, &urow, query, publicID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return ur.toDomainUser(&urow)
}

func (ur *UserRepository) toDomainUser(row *rows.UserRow) (*domain.User, error) {
	user := &domain.User{
		ID:           row.ID,
		PublicID:     row.PublicID,
		Name:         row.Name,
		PasswordHash: row.Password,
		Role:         row.Role,
	}
	if row.Email.Valid {
		email, err := ur.emailCipher.Decrypt(row.Email.String)
		if err != nil {
			return nil, err
		}
		user.Email = email
	}
	if row.FullName.Valid {
		fullName, err := ur.dataCipher.Decrypt("full_name", row.FullName.String)
		if err != nil {
			return nil, err
		}
		user.FullName = fullName
	}
	if row.Course.Valid {
		course, err := ur.dataCipher.Decrypt("course", row.Course.String)
		if err != nil {
			return nil, err
		}
		user.Course, err = strconv.Atoi(course)
		if err != nil {
			return nil, err
		}
	}
	if row.UniversityID.Valid {
		user.UniversityID = row.UniversityID.Int64
	}
	return user, nil
}

func (ur *UserRepository) ChangePassword(ctx context.Context, user_id int64, newPasswordHash string) error {
	query := `UPDATE users SET pass = $1 WHERE id = $2`
	_, err := ur.db.ExecContext(ctx, query, newPasswordHash, user_id)
	return err
}
