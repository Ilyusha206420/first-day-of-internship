package sqlite_repo

import (
	"fmt"
	"os"

	"github.com/jmoiron/sqlx"
)

func CreateTebles(db *sqlx.DB, scriptPath string) error {
	query, err := os.ReadFile(scriptPath)
	if err != nil {
		return err
	}

	_, err = db.Exec(string(query))
	if err != nil {
		return err
	}
	return MigrateUserSchema(db)
}

func MigrateUserSchema(db *sqlx.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS universities (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name_encrypted TEXT NOT NULL,
		name_hash TEXT NOT NULL UNIQUE
	)`); err != nil {
		return fmt.Errorf("create universities table: %w", err)
	}

	requiredColumns := map[string]string{
		"email_encrypted":     `ALTER TABLE users ADD COLUMN email_encrypted TEXT`,
		"email_hash":          `ALTER TABLE users ADD COLUMN email_hash TEXT`,
		"full_name_encrypted": `ALTER TABLE users ADD COLUMN full_name_encrypted TEXT`,
		"course_encrypted":    `ALTER TABLE users ADD COLUMN course_encrypted TEXT`,
		"university_id":       `ALTER TABLE users ADD COLUMN university_id INTEGER REFERENCES universities (id)`,
		"role":                `ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'player'`,
	}
	var columns []struct {
		Name string `db:"name"`
	}
	if err := db.Select(&columns, `SELECT name FROM pragma_table_info('users')`); err != nil {
		return fmt.Errorf("inspect users table: %w", err)
	}
	for _, column := range columns {
		delete(requiredColumns, column.Name)
	}
	for column, statement := range requiredColumns {
		if _, err := db.Exec(statement); err != nil {
			return fmt.Errorf("add users.%s column: %w", column, err)
		}
	}
	var nodesTableExists bool
	if err := db.Get(&nodesTableExists, `SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'nodes')`); err != nil {
		return fmt.Errorf("check graph nodes table: %w", err)
	}
	if nodesTableExists {
		var nodeColumns []struct {
			Name string `db:"name"`
		}
		if err := db.Select(&nodeColumns, `SELECT name FROM pragma_table_info('nodes')`); err != nil {
			return fmt.Errorf("inspect graph nodes table: %w", err)
		}
		hasScenarioID := false
		for _, column := range nodeColumns {
			if column.Name == "symptom_complex_id" {
				hasScenarioID = true
				break
			}
		}
		if !hasScenarioID {
			if _, err := db.Exec(`ALTER TABLE nodes ADD COLUMN symptom_complex_id TEXT NOT NULL DEFAULT ''`); err != nil {
				return fmt.Errorf("add nodes.symptom_complex_id column: %w", err)
			}
		}
	}
	if _, err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS users_email_hash_unique ON users (email_hash) WHERE email_hash IS NOT NULL`); err != nil {
		return fmt.Errorf("create unique email index: %w", err)
	}
	statements := []string{
		`CREATE TABLE IF NOT EXISTS dialog_sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			symptom_complex_id TEXT NOT NULL DEFAULT '',
			diagnosis_id TEXT,
			started_at INTEGER NOT NULL,
			ended_at INTEGER
		)`,
		`CREATE TABLE IF NOT EXISTS dialog_messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id INTEGER NOT NULL REFERENCES dialog_sessions (id) ON DELETE CASCADE,
			step INTEGER NOT NULL,
			speaker TEXT NOT NULL,
			content_encrypted TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			UNIQUE (session_id, step)
		)`,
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
			session_id INTEGER NOT NULL REFERENCES dialog_sessions (id) ON DELETE CASCADE,
			test_id TEXT NOT NULL,
			symptom_complex_id TEXT NOT NULL,
			title TEXT NOT NULL,
			category TEXT NOT NULL,
			result_encrypted TEXT NOT NULL,
			selected_at INTEGER NOT NULL,
			PRIMARY KEY (session_id, test_id)
		)`,
		`CREATE INDEX IF NOT EXISTS dialog_sessions_user_started ON dialog_sessions (user_id, started_at DESC)`,
		`CREATE INDEX IF NOT EXISTS dialog_messages_session_step ON dialog_messages (session_id, step)`,
		`CREATE INDEX IF NOT EXISTS dialog_tests_session_selected ON dialog_tests (session_id, selected_at)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			return fmt.Errorf("create dialog history schema: %w", err)
		}
	}
	var dialogColumns []struct {
		Name string `db:"name"`
	}
	if err := db.Select(&dialogColumns, `SELECT name FROM pragma_table_info('dialog_sessions')`); err != nil {
		return fmt.Errorf("inspect dialog sessions table: %w", err)
	}
	hasSymptomComplexID := false
	hasDiagnosisID := false
	for _, column := range dialogColumns {
		if column.Name == "symptom_complex_id" {
			hasSymptomComplexID = true
		}
		if column.Name == "diagnosis_id" {
			hasDiagnosisID = true
		}
	}
	if !hasSymptomComplexID {
		if _, err := db.Exec(`ALTER TABLE dialog_sessions ADD COLUMN symptom_complex_id TEXT NOT NULL DEFAULT ''`); err != nil {
			return fmt.Errorf("add dialog_sessions.symptom_complex_id column: %w", err)
		}
	}
	if !hasDiagnosisID {
		if _, err := db.Exec(`ALTER TABLE dialog_sessions ADD COLUMN diagnosis_id TEXT`); err != nil {
			return fmt.Errorf("add dialog_sessions.diagnosis_id column: %w", err)
		}
	}
	return nil
}
