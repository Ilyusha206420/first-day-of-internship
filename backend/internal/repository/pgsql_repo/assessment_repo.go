package pgsql_repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/jmoiron/sqlx"
)

type AssessmentRepository struct {
	db *sqlx.DB
}

func NewAssessmentRepository(db *sqlx.DB) *AssessmentRepository {
	return &AssessmentRepository{db: db}
}

func (r *AssessmentRepository) Sync(ctx context.Context, complexes []*domain.SymptomComplex) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin assessment sync: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM assessment_tests`); err != nil {
		return fmt.Errorf("clear assessment tests: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM assessment_complexes`); err != nil {
		return fmt.Errorf("clear assessment complexes: %w", err)
	}
	for _, complex := range complexes {
		if _, err := tx.ExecContext(ctx, `INSERT INTO assessment_complexes (id, title) VALUES ($1, $2)`, complex.ID, complex.Title); err != nil {
			return fmt.Errorf("insert assessment complex %q: %w", complex.ID, err)
		}
		for i, test := range complex.Tests {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO assessment_tests (symptom_complex_id, id, sort_order, title, category, description, result_json) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				complex.ID, test.ID, i, test.Title, test.Category, test.Description, string(test.Result),
			); err != nil {
				return fmt.Errorf("insert assessment test %q: %w", test.ID, err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit assessment sync: %w", err)
	}
	return nil
}

func (r *AssessmentRepository) FindComplex(ctx context.Context, id string) (*domain.SymptomComplex, error) {
	var complex domain.SymptomComplex
	if err := r.db.GetContext(ctx, &complex, `SELECT id, title FROM assessment_complexes WHERE id = $1`, id); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &complex, nil
}

func (r *AssessmentRepository) List(ctx context.Context, complexID string) ([]*domain.AssessmentTest, error) {
	var rows []assessmentTestRow
	if err := r.db.SelectContext(ctx, &rows,
		`SELECT id, symptom_complex_id, title, category, description, result_json
		 FROM assessment_tests WHERE symptom_complex_id = $1 ORDER BY sort_order`,
		complexID,
	); err != nil {
		return nil, err
	}
	tests := make([]*domain.AssessmentTest, 0, len(rows))
	for _, row := range rows {
		test, err := row.toDomain()
		if err != nil {
			return nil, err
		}
		tests = append(tests, test)
	}
	return tests, nil
}

func (r *AssessmentRepository) Find(ctx context.Context, complexID, testID string) (*domain.AssessmentTest, error) {
	var row assessmentTestRow
	if err := r.db.GetContext(ctx, &row,
		`SELECT id, symptom_complex_id, title, category, description, result_json
		 FROM assessment_tests WHERE symptom_complex_id = $1 AND id = $2`,
		complexID, testID,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return row.toDomain()
}

type assessmentTestRow struct {
	ID               string `db:"id"`
	SymptomComplexID string `db:"symptom_complex_id"`
	Title            string `db:"title"`
	Category         string `db:"category"`
	Description      string `db:"description"`
	Result           string `db:"result_json"`
}

func (r assessmentTestRow) toDomain() (*domain.AssessmentTest, error) {
	if !json.Valid([]byte(r.Result)) {
		return nil, fmt.Errorf("stored assessment result for %q is invalid JSON", r.ID)
	}
	return &domain.AssessmentTest{
		ID: r.ID, SymptomComplexID: r.SymptomComplexID, Title: r.Title,
		Category: r.Category, Description: r.Description, Result: json.RawMessage(r.Result),
	}, nil
}
