package sqlite_repo

import (
	"context"
	"database/sql"
	"errors"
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

func (ur *UserRepository) FindByName(ctx context.Context, name string) (*domain.User, error) {
	var urow rows.UserRow
	query := `SELECT id, public_id, name, pass, email_encrypted, full_name_encrypted, course_encrypted, university_id, role FROM users WHERE name = ?`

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
	query := `SELECT id, public_id, name, pass, email_encrypted, full_name_encrypted, course_encrypted, university_id, role FROM users WHERE email_hash = ?`
	err := ur.db.GetContext(ctx, &urow, query, emailHash)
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

func (ur *UserRepository) Add(ctx context.Context, u *domain.User) error {
	pubID := uuid.New()
	var encryptedEmail, emailHash any
	if u.Email != "" {
		encrypted, err := ur.emailCipher.Encrypt(u.Email)
		if err != nil {
			return err
		}
		encryptedEmail = encrypted
		emailHash = ur.emailCipher.LookupHash(u.Email)
	}
	var encryptedName, encryptedCourse, universityID any
	var err error
	if u.FullName != "" {
		encryptedName, err = ur.dataCipher.Encrypt("full_name", u.FullName)
		if err != nil {
			return err
		}
	}
	if u.Course > 0 {
		encryptedCourse, err = ur.dataCipher.Encrypt("course", strconv.Itoa(u.Course))
		if err != nil {
			return err
		}
	}
	if u.UniversityID > 0 {
		universityID = u.UniversityID
	}
	if u.Role == "" {
		u.Role = domain.RolePlayer
	}
	query := `
		INSERT INTO users (
			public_id, name, pass, email_encrypted, email_hash,
			full_name_encrypted, course_encrypted, university_id, role
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id, public_id`
	return ur.db.QueryRowxContext(ctx, query, pubID, u.Name, u.PasswordHash, encryptedEmail, emailHash,
		encryptedName, encryptedCourse, universityID, u.Role).Scan(&u.ID, &u.PublicID)
}

func (ur *UserRepository) SetRole(ctx context.Context, userID int64, role string) error {
	_, err := ur.db.ExecContext(ctx, `UPDATE users SET role = ? WHERE id = ?`, role, userID)
	return err
}

func (ur *UserRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	var urow rows.UserRow
	query := `SELECT id, public_id, name, pass, email_encrypted, full_name_encrypted, course_encrypted, university_id, role FROM users WHERE id = ?`

	err := ur.db.GetContext(ctx, &urow, query, id)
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
	query := `SELECT id, public_id, name, pass, email_encrypted, full_name_encrypted, course_encrypted, university_id, role FROM users WHERE public_id = ?`

	err := ur.db.GetContext(ctx, &urow, query, publicID.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return ur.toDomainUser(&urow)
}
