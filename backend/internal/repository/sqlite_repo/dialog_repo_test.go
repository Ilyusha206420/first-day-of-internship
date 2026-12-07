package sqlite_repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/security"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func TestDialogHistoryIsEncryptedAndScopedToUniversity(t *testing.T) {
	ctx := context.Background()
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
	emailCipher, err := security.NewEmailCipher("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	dataCipher, err := security.NewPersonalDataCipher("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}

	universityRepo := NewUniversityRepository(db, dataCipher)
	firstUniversity := &domain.University{Name: "First University"}
	secondUniversity := &domain.University{Name: "Second University"}
	if err := universityRepo.Add(ctx, firstUniversity); err != nil {
		t.Fatal(err)
	}
	if err := universityRepo.Add(ctx, secondUniversity); err != nil {
		t.Fatal(err)
	}

	userRepo := NewUserRepository(db, emailCipher, dataCipher)
	firstUser := &domain.User{
		Name: "first", Email: "first@example.com", FullName: "First Person",
		Course: 1, UniversityID: firstUniversity.ID, Role: domain.RolePlayer, PasswordHash: "hash",
	}
	secondUser := &domain.User{
		Name: "second", Email: "second@example.com", FullName: "Second Person",
		Course: 3, UniversityID: secondUniversity.ID, Role: domain.RolePlayer, PasswordHash: "hash",
	}
	if err := userRepo.Add(ctx, firstUser); err != nil {
		t.Fatal(err)
	}
	if err := userRepo.Add(ctx, secondUser); err != nil {
		t.Fatal(err)
	}

	dialogRepo := NewDialogRepository(db, dataCipher)
	startedAt := time.Now().UTC()
	firstDialogID, err := dialogRepo.CreateSession(ctx, firstUser.ID, "complex-a", startedAt)
	if err != nil {
		t.Fatal(err)
	}
	secondDialogID, err := dialogRepo.CreateSession(ctx, secondUser.ID, "complex-b", startedAt)
	if err != nil {
		t.Fatal(err)
	}
	if err := dialogRepo.AddTurn(ctx, firstDialogID, 1, "hello player", "hello NPC"); err != nil {
		t.Fatal(err)
	}
	dialogTest := &domain.DialogTest{
		ID: "mmpi", SymptomComplexID: "complex-a", Title: "MMPI", Category: "Личность",
		Result: json.RawMessage(`{"profile":[51,88,58]}`), SelectedAt: startedAt,
	}
	if err := dialogRepo.AddTest(ctx, firstDialogID, dialogTest); err != nil {
		t.Fatal(err)
	}
	if err := dialogRepo.SetDiagnosis(ctx, firstDialogID, "complex-b"); err != nil {
		t.Fatal(err)
	}

	var storedMessage string
	if err := db.Get(&storedMessage, `SELECT content_encrypted FROM dialog_messages WHERE session_id = ? ORDER BY step LIMIT 1`, firstDialogID); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(storedMessage, "hello player") {
		t.Fatal("dialog content must not be stored in plaintext")
	}
	var storedTestResult string
	if err := db.Get(&storedTestResult, `SELECT result_encrypted FROM dialog_tests WHERE session_id = ? AND test_id = ?`, firstDialogID, dialogTest.ID); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(storedTestResult, string(dialogTest.Result)) {
		t.Fatal("assessment result must not be stored in plaintext")
	}

	dialogs, err := dialogRepo.List(ctx, firstUser.ID, firstUniversity.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(dialogs) != 1 || dialogs[0].ID != firstDialogID || dialogs[0].FullName != firstUser.FullName {
		t.Fatalf("reader sees dialogs %#v, want only own university", dialogs)
	}
	denied, err := dialogRepo.Get(ctx, secondDialogID, firstUser.ID, firstUniversity.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if denied != nil {
		t.Fatalf("cross-university dialog lookup returned %#v", denied)
	}
	detail, err := dialogRepo.Get(ctx, firstDialogID, firstUser.ID, firstUniversity.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if detail == nil || detail.SymptomComplexID != "complex-a" || detail.DiagnosisID != "complex-b" ||
		len(detail.Messages) != 2 ||
		detail.Messages[0].Content != "hello player" || detail.Messages[1].Content != "hello NPC" {
		t.Fatalf("dialog detail = %#v, want decrypted player/NPC turn", detail)
	}
	if len(detail.Tests) != 1 || detail.Tests[0].ID != dialogTest.ID ||
		string(detail.Tests[0].Result) != string(dialogTest.Result) {
		t.Fatalf("dialog tests = %#v, want one decrypted assessment result", detail.Tests)
	}
	allDialogs, err := dialogRepo.List(ctx, 0, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(allDialogs) != 2 {
		t.Fatalf("admin sees %d dialogs, want 2", len(allDialogs))
	}
	if err := dialogRepo.FinishSession(ctx, firstDialogID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := dialogRepo.FinishOpenSessions(ctx, time.Now()); err != nil {
		t.Fatal(err)
	}

	var endedAt sql.NullInt64
	if err := db.Get(&endedAt, `SELECT ended_at FROM dialog_sessions WHERE id = ?`, secondDialogID); err != nil {
		t.Fatal(err)
	}
	if !endedAt.Valid {
		t.Fatal("unfinished session should be closed on shutdown")
	}
}

func TestMigrationAddsDiagnosisToExistingDialogSessions(t *testing.T) {
	db, err := sqlx.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`CREATE TABLE users (
		id INTEGER PRIMARY KEY,
		public_id TEXT,
		name TEXT,
		pass TEXT
	)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE dialog_sessions (
		id INTEGER PRIMARY KEY,
		user_id INTEGER NOT NULL,
		started_at INTEGER NOT NULL,
		ended_at INTEGER
	)`); err != nil {
		t.Fatal(err)
	}
	if err := MigrateUserSchema(db); err != nil {
		t.Fatal(err)
	}

	var columnCount int
	if err := db.Get(&columnCount,
		`SELECT COUNT(*) FROM pragma_table_info('dialog_sessions') WHERE name = 'diagnosis_id'`,
	); err != nil {
		t.Fatal(err)
	}
	if columnCount != 1 {
		t.Fatalf("diagnosis_id columns = %d, want one after migration", columnCount)
	}
}
