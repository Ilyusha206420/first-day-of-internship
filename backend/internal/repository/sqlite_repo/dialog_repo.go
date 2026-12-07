package sqlite_repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/security"
	"github.com/jmoiron/sqlx"
)

type DialogRepository struct {
	db     *sqlx.DB
	cipher *security.PersonalDataCipher
}

func NewDialogRepository(db *sqlx.DB, cipher *security.PersonalDataCipher) *DialogRepository {
	return &DialogRepository{db: db, cipher: cipher}
}

func (r *DialogRepository) CreateSession(ctx context.Context, userID int64, symptomComplexID string, startedAt time.Time) (int64, error) {
	var id int64
	err := r.db.QueryRowxContext(ctx,
		`INSERT INTO dialog_sessions (user_id, symptom_complex_id, started_at) VALUES (?, ?, ?) RETURNING id`,
		userID, symptomComplexID, startedAt.UTC().UnixNano(),
	).Scan(&id)
	return id, err
}

func (r *DialogRepository) AddTurn(ctx context.Context, sessionID, step int64, playerText, npcText string) error {
	playerCipher, err := r.cipher.Encrypt("dialog_message", playerText)
	if err != nil {
		return err
	}
	npcCipher, err := r.cipher.Encrypt("dialog_message", npcText)
	if err != nil {
		return err
	}
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now().UTC().UnixNano()
	insert := `INSERT INTO dialog_messages (session_id, step, speaker, content_encrypted, created_at) VALUES (?, ?, ?, ?, ?)`
	if _, err := tx.ExecContext(ctx, insert, sessionID, step, "player", playerCipher, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, insert, sessionID, step+1, "npc", npcCipher, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *DialogRepository) AddTest(ctx context.Context, sessionID int64, test *domain.DialogTest) error {
	resultCipher, err := r.cipher.Encrypt("dialog_test_result", string(test.Result))
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx,
		`INSERT INTO dialog_tests (session_id, test_id, symptom_complex_id, title, category, result_encrypted, selected_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sessionID, test.ID, test.SymptomComplexID, test.Title, test.Category,
		resultCipher, test.SelectedAt.UTC().UnixNano(),
	)
	return err
}

func (r *DialogRepository) SetDiagnosis(ctx context.Context, sessionID int64, diagnosisID string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE dialog_sessions SET diagnosis_id = ? WHERE id = ? AND ended_at IS NULL AND (diagnosis_id IS NULL OR diagnosis_id = ?)`,
		diagnosisID, sessionID, diagnosisID,
	)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *DialogRepository) FinishSession(ctx context.Context, sessionID int64, endedAt time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE dialog_sessions SET ended_at = ? WHERE id = ? AND ended_at IS NULL`,
		endedAt.UTC().UnixNano(), sessionID,
	)
	return err
}

func (r *DialogRepository) FinishOpenSessions(ctx context.Context, endedAt time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE dialog_sessions SET ended_at = ? WHERE ended_at IS NULL`,
		endedAt.UTC().UnixNano(),
	)
	return err
}

func (r *DialogRepository) List(ctx context.Context, userID, universityID int64, includeAll bool) ([]*domain.Dialog, error) {
	all := 0
	if includeAll {
		all = 1
	}
	var rows []sqliteDialogRow
	query := `
		SELECT s.id, s.user_id, s.symptom_complex_id, COALESCE(ac.title, '') AS symptom_complex_title,
		       s.diagnosis_id, COALESCE(diagnosis.title, '') AS diagnosis_title,
		       s.started_at, s.ended_at, u.full_name_encrypted, u.course_encrypted
		FROM dialog_sessions s
		LEFT JOIN assessment_complexes ac ON ac.id = s.symptom_complex_id
		LEFT JOIN assessment_complexes diagnosis ON diagnosis.id = s.diagnosis_id
		JOIN users u ON u.id = s.user_id
		WHERE (? = 1 OR (? > 0 AND u.university_id = ?) OR s.user_id = ?)
		ORDER BY s.started_at DESC
		LIMIT 200`
	if err := r.db.SelectContext(ctx, &rows, query, all, universityID, universityID, userID); err != nil {
		return nil, err
	}
	dialogs := make([]*domain.Dialog, 0, len(rows))
	for _, row := range rows {
		dialog, err := r.toDomainDialog(row)
		if err != nil {
			return nil, err
		}
		dialogs = append(dialogs, dialog)
	}
	return dialogs, nil
}

func (r *DialogRepository) Get(ctx context.Context, sessionID, userID, universityID int64, includeAll bool) (*domain.Dialog, error) {
	all := 0
	if includeAll {
		all = 1
	}
	var row sqliteDialogRow
	query := `
		SELECT s.id, s.user_id, s.symptom_complex_id, COALESCE(ac.title, '') AS symptom_complex_title,
		       s.diagnosis_id, COALESCE(diagnosis.title, '') AS diagnosis_title,
		       s.started_at, s.ended_at, u.full_name_encrypted, u.course_encrypted
		FROM dialog_sessions s
		LEFT JOIN assessment_complexes ac ON ac.id = s.symptom_complex_id
		LEFT JOIN assessment_complexes diagnosis ON diagnosis.id = s.diagnosis_id
		JOIN users u ON u.id = s.user_id
		WHERE s.id = ? AND (? = 1 OR (? > 0 AND u.university_id = ?) OR s.user_id = ?)`
	if err := r.db.GetContext(ctx, &row, query, sessionID, all, universityID, universityID, userID); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	dialog, err := r.toDomainDialog(row)
	if err != nil {
		return nil, err
	}

	var messages []struct {
		Step      int64  `db:"step"`
		Speaker   string `db:"speaker"`
		Content   string `db:"content_encrypted"`
		CreatedAt int64  `db:"created_at"`
	}
	if err := r.db.SelectContext(ctx, &messages,
		`SELECT step, speaker, content_encrypted, created_at FROM dialog_messages WHERE session_id = ? ORDER BY step`,
		sessionID,
	); err != nil {
		return nil, err
	}
	dialog.Messages = make([]domain.DialogMessage, 0, len(messages))
	for _, message := range messages {
		content, err := r.cipher.Decrypt("dialog_message", message.Content)
		if err != nil {
			return nil, err
		}
		dialog.Messages = append(dialog.Messages, domain.DialogMessage{
			Step: message.Step, Speaker: message.Speaker, Content: content,
			CreatedAt: time.Unix(0, message.CreatedAt).UTC(),
		})
	}

	var testRows []struct {
		ID               string `db:"test_id"`
		SymptomComplexID string `db:"symptom_complex_id"`
		Title            string `db:"title"`
		Category         string `db:"category"`
		Result           string `db:"result_encrypted"`
		SelectedAt       int64  `db:"selected_at"`
	}
	if err := r.db.SelectContext(ctx, &testRows,
		`SELECT test_id, symptom_complex_id, title, category, result_encrypted, selected_at
		 FROM dialog_tests WHERE session_id = ? ORDER BY selected_at, test_id`,
		sessionID,
	); err != nil {
		return nil, err
	}
	dialog.Tests = make([]domain.DialogTest, 0, len(testRows))
	for _, row := range testRows {
		result, err := r.cipher.Decrypt("dialog_test_result", row.Result)
		if err != nil {
			return nil, err
		}
		if !json.Valid([]byte(result)) {
			return nil, fmt.Errorf("stored result for test %q is invalid JSON", row.ID)
		}
		dialog.Tests = append(dialog.Tests, domain.DialogTest{
			ID: row.ID, SymptomComplexID: row.SymptomComplexID,
			Title: row.Title, Category: row.Category, Result: json.RawMessage(result),
			SelectedAt: time.Unix(0, row.SelectedAt).UTC(),
		})
	}
	return dialog, nil
}

type sqliteDialogRow struct {
	ID                  int64          `db:"id"`
	UserID              int64          `db:"user_id"`
	SymptomComplexID    string         `db:"symptom_complex_id"`
	SymptomComplexTitle string         `db:"symptom_complex_title"`
	DiagnosisID         sql.NullString `db:"diagnosis_id"`
	DiagnosisTitle      string         `db:"diagnosis_title"`
	StartedAt           int64          `db:"started_at"`
	EndedAt             sql.NullInt64  `db:"ended_at"`
	FullName            sql.NullString `db:"full_name_encrypted"`
	Course              sql.NullString `db:"course_encrypted"`
}

func (r *DialogRepository) toDomainDialog(row sqliteDialogRow) (*domain.Dialog, error) {
	dialog := &domain.Dialog{
		ID: row.ID, UserID: row.UserID, SymptomComplexID: row.SymptomComplexID,
		SymptomComplexTitle: row.SymptomComplexTitle,
		DiagnosisTitle:      row.DiagnosisTitle,
		StartedAt:           time.Unix(0, row.StartedAt).UTC(),
	}
	if row.DiagnosisID.Valid {
		dialog.DiagnosisID = row.DiagnosisID.String
	}
	if row.EndedAt.Valid {
		endedAt := time.Unix(0, row.EndedAt.Int64).UTC()
		dialog.EndedAt = &endedAt
	}
	if row.FullName.Valid {
		fullName, err := r.cipher.Decrypt("full_name", row.FullName.String)
		if err != nil {
			return nil, err
		}
		dialog.FullName = fullName
	}
	if row.Course.Valid {
		course, err := r.cipher.Decrypt("course", row.Course.String)
		if err != nil {
			return nil, err
		}
		dialog.Course, err = strconv.Atoi(course)
		if err != nil {
			return nil, fmt.Errorf("decode user course: %w", err)
		}
	}
	return dialog, nil
}
