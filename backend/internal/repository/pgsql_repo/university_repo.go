package pgsql_repo

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/security"
	"github.com/jmoiron/sqlx"
)

type UniversityRepository struct {
	db     *sqlx.DB
	cipher *security.PersonalDataCipher
}

func NewUniversityRepository(db *sqlx.DB, cipher *security.PersonalDataCipher) *UniversityRepository {
	return &UniversityRepository{db: db, cipher: cipher}
}

func (r *UniversityRepository) Add(ctx context.Context, university *domain.University) error {
	normalized := strings.ToLower(strings.TrimSpace(university.Name))
	encrypted, err := r.cipher.Encrypt("university_name", strings.TrimSpace(university.Name))
	if err != nil {
		return err
	}
	query := `INSERT INTO universities (name_encrypted, name_hash) VALUES ($1, $2) RETURNING id`
	return r.db.QueryRowxContext(ctx, query, encrypted, r.cipher.UniversityLookupHash(normalized)).Scan(&university.ID)
}

func (r *UniversityRepository) FindByID(ctx context.Context, id int64) (*domain.University, error) {
	var row struct {
		ID   int64  `db:"id"`
		Name string `db:"name_encrypted"`
	}
	if err := r.db.GetContext(ctx, &row, `SELECT id, name_encrypted FROM universities WHERE id = $1`, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	name, err := r.cipher.Decrypt("university_name", row.Name)
	if err != nil {
		return nil, err
	}
	return &domain.University{ID: row.ID, Name: name}, nil
}

func (r *UniversityRepository) List(ctx context.Context) ([]*domain.University, error) {
	var rows []struct {
		ID   int64  `db:"id"`
		Name string `db:"name_encrypted"`
	}
	if err := r.db.SelectContext(ctx, &rows, `SELECT id, name_encrypted FROM universities ORDER BY id`); err != nil {
		return nil, err
	}
	universities := make([]*domain.University, 0, len(rows))
	for _, row := range rows {
		name, err := r.cipher.Decrypt("university_name", row.Name)
		if err != nil {
			return nil, err
		}
		universities = append(universities, &domain.University{ID: row.ID, Name: name})
	}
	return universities, nil
}

func (r *UniversityRepository) FindByHash(ctx context.Context, hash string) (*domain.University, error) {
	var row struct {
		ID   int64  `db:"id"`
		Name string `db:"name_encrypted"`
	}
	err := r.db.GetContext(ctx, &row, `SELECT id, name_encrypted FROM universities WHERE name_hash = $1`, hash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	name, err := r.cipher.Decrypt("university_name", row.Name)
	if err != nil {
		return nil, err
	}
	return &domain.University{ID: row.ID, Name: name}, nil
}
