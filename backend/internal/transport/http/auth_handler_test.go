package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/domain"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/repository/sqlite_repo"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/security"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/seed"
	"github.com/Ilyusha206420/first-day-of-internship/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

type testGameNodeRepository struct {
	nodes []*domain.Node
	edges map[int64][]int64
}

func (r *testGameNodeRepository) FindByMethod(_ context.Context, method string) ([]*domain.Node, error) {
	var nodes []*domain.Node
	for _, node := range r.nodes {
		if node.Method == method {
			nodes = append(nodes, node)
		}
	}
	return nodes, nil
}

func (r *testGameNodeRepository) FindNext(_ context.Context, nodeID int64) ([]*domain.Node, error) {
	var nodes []*domain.Node
	for _, targetID := range r.edges[nodeID] {
		for _, node := range r.nodes {
			if node.ID == targetID {
				nodes = append(nodes, node)
				break
			}
		}
	}
	return nodes, nil
}

func TestRegisterAndLoginWithEmail(t *testing.T) {
	gin.SetMode(gin.TestMode)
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
	if err := sqlite_repo.MigrateUserSchema(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE tokens (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		refresh_token TEXT NOT NULL UNIQUE,
		expires_at INTEGER NOT NULL,
		user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE
	)`); err != nil {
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
	userRepo := sqlite_repo.NewUserRepository(db, emailCipher, dataCipher)
	universityRepo := sqlite_repo.NewUniversityRepository(db, dataCipher)
	university := &domain.University{Name: "Example University"}
	if err := universityRepo.Add(t.Context(), university); err != nil {
		t.Fatal(err)
	}
	tokenRepo := sqlite_repo.NewTokenRepo(db, userRepo)
	authService := services.NewAuthService(userRepo, emailCipher)
	sessionService := services.NewSessionService(userRepo, tokenRepo, "test-jwt-secret", time.Minute, time.Hour)
	handler := NewAuthHandler(authService, sessionService, universityRepo, time.Minute, time.Hour, false)

	router := gin.New()
	router.GET("/universities", handler.PublicUniversities)
	router.POST("/register", handler.Register)
	router.POST("/login", handler.Login)

	register := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(
		`{"email":"Person@example.com","password":"password123","full_name":"Person Example","course":2,"university_id":1,"role":"reader"}`,
	))
	register.Header.Set("Content-Type", "application/json")
	registerResponse := httptest.NewRecorder()
	router.ServeHTTP(registerResponse, register)
	if registerResponse.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body = %s", registerResponse.Code, registerResponse.Body)
	}
	registered, err := userRepo.FindByEmail(t.Context(), emailCipher.LookupHash("person@example.com"))
	if err != nil {
		t.Fatal(err)
	}
	if registered == nil || registered.Role != domain.RolePlayer ||
		registered.FullName != "Person Example" || registered.Course != 2 ||
		registered.UniversityID != university.ID {
		t.Fatalf("self-registered user = %#v", registered)
	}

	login := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(
		`{"email":"person@example.com","password":"password123"}`,
	))
	login.Header.Set("Content-Type", "application/json")
	loginResponse := httptest.NewRecorder()
	router.ServeHTTP(loginResponse, login)
	if loginResponse.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", loginResponse.Code, loginResponse.Body)
	}
	if len(loginResponse.Result().Cookies()) != 2 {
		t.Fatalf("login returned %d cookies, want access and refresh tokens", len(loginResponse.Result().Cookies()))
	}

	internalNode := domain.NewNode(2, domain.NodeMethodInternalMsg, nil)
	internalNode.SymptomComplexID = "schizophrenic-symptom-complex"
	graph := &testGameNodeRepository{
		nodes: []*domain.Node{
			domain.NewNode(1, domain.NodeMethodStartPoint, nil),
			internalNode,
			domain.NewNode(3, domain.NodeMethodPlayerReplica, domain.NewContent(0, "Player prompt")),
			domain.NewNode(4, domain.NodeMethodNPCReplica, domain.NewContent(0, "NPC answer")),
			domain.NewNode(5, domain.NodeMethodAssessmentPoint, nil),
			domain.NewNode(6, domain.NodeMethodPlayerReplica, domain.NewContent(0, "Ending prompt")),
			domain.NewNode(7, domain.NodeMethodNPCReplica, domain.NewContent(0, "Ending answer")),
			domain.NewNode(8, domain.NodeMethodPlayerReplica, domain.NewContent(0, "Final prompt")),
			domain.NewNode(9, domain.NodeMethodNPCReplica, domain.NewContent(0, "Final answer")),
			domain.NewNode(10, domain.NodeMethodExitPoint, nil),
		},
		edges: map[int64][]int64{
			1: {2}, 2: {3}, 3: {4}, 4: {5}, 5: {6},
			6: {7}, 7: {8}, 8: {9}, 9: {10},
		},
	}
	dialogRepo := sqlite_repo.NewDialogRepository(db, dataCipher)
	dialogService := services.NewDialogService(dialogRepo)
	gameService := services.NewGameService(graph)
	gameHandler := NewGameHandler(gameService, dialogService, userRepo)
	assessmentRepo := sqlite_repo.NewAssessmentRepository(db)
	testsPath := filepath.Join("..", "..", "..", "data", "tests", "tests.json")
	if err := seed.CompareAndSeedTests(t.Context(), testsPath, assessmentRepo); err != nil {
		t.Fatal(err)
	}
	mmpiTest, err := assessmentRepo.Find(t.Context(), "schizophrenic-symptom-complex", "mmpi")
	if err != nil || mmpiTest == nil {
		t.Fatalf("load seeded MMPI test: test=%#v, err=%v", mmpiTest, err)
	}
	testResult := append(json.RawMessage(nil), mmpiTest.Result...)
	assessmentHandler := NewAssessmentHandler(
		services.NewAssessmentService(assessmentRepo), dialogService, gameService, userRepo,
	)
	historyHandler := NewDialogHistoryHandler(dialogService, userRepo)
	protected := router.Group("/api")
	protected.Use(AuthMiddleware(sessionService))
	protected.POST("/game/start", gameHandler.Start)
	protected.POST("/game/move", gameHandler.Move)
	protected.POST("/game/ending", gameHandler.StartEnding)
	protected.GET("/tests", assessmentHandler.List)
	protected.POST("/game/tests", assessmentHandler.Select)
	protected.GET("/game/diagnoses", assessmentHandler.Diagnoses)
	protected.POST("/game/diagnosis", assessmentHandler.SelectDiagnosis)
	protected.GET("/dialogs", historyHandler.List)
	protected.GET("/dialogs/:id", historyHandler.Get)

	callProtected := func(method, path, body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		for _, cookie := range loginResponse.Result().Cookies() {
			request.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}
	startResponse := callProtected(http.MethodPost, "/api/game/start", "")
	if startResponse.Code != http.StatusOK {
		t.Fatalf("game start status = %d, body = %s", startResponse.Code, startResponse.Body)
	}
	var startResult struct {
		Choices []nodeResponse `json:"choices"`
	}
	if err := json.Unmarshal(startResponse.Body.Bytes(), &startResult); err != nil {
		t.Fatal(err)
	}
	if len(startResult.Choices) != 1 || startResult.Choices[0].ID != 3 {
		t.Fatalf("game start choices = %#v", startResult.Choices)
	}

	testsBeforeEndResponse := callProtected(http.MethodGet, "/api/tests", "")
	if testsBeforeEndResponse.Code != http.StatusConflict {
		t.Fatalf("assessment catalog before dialog end status = %d, body = %s", testsBeforeEndResponse.Code, testsBeforeEndResponse.Body)
	}
	selectionBeforeEndResponse := callProtected(http.MethodPost, "/api/game/tests", `{"test_id":"mmpi"}`)
	if selectionBeforeEndResponse.Code != http.StatusConflict {
		t.Fatalf("assessment selection before dialog end status = %d, body = %s", selectionBeforeEndResponse.Code, selectionBeforeEndResponse.Body)
	}

	moveResponse := callProtected(http.MethodPost, "/api/game/move", `{"choice":3}`)
	if moveResponse.Code != http.StatusOK {
		t.Fatalf("game move status = %d, body = %s", moveResponse.Code, moveResponse.Body)
	}
	var moveResult struct {
		Nodes    []nodeResponse `json:"nodes"`
		Choices  []nodeResponse `json:"choices"`
		Finished bool           `json:"finished"`
		Phase    string         `json:"phase"`
	}
	if err := json.Unmarshal(moveResponse.Body.Bytes(), &moveResult); err != nil {
		t.Fatal(err)
	}
	if len(moveResult.Nodes) != 1 || moveResult.Nodes[0].Content != "NPC answer" ||
		!moveResult.Finished || moveResult.Phase != "tests" {
		t.Fatalf("game move result = %#v", moveResult)
	}

	testsResponse := callProtected(http.MethodGet, "/api/tests", "")
	if testsResponse.Code != http.StatusOK {
		t.Fatalf("assessment catalog status = %d, body = %s", testsResponse.Code, testsResponse.Body)
	}
	var catalogResult struct {
		Tests []assessmentTestSummary `json:"tests"`
	}
	if err := json.Unmarshal(testsResponse.Body.Bytes(), &catalogResult); err != nil {
		t.Fatal(err)
	}
	if len(catalogResult.Tests) != 20 {
		t.Fatalf("assessment catalog has %d tests, want 20", len(catalogResult.Tests))
	}
	if strings.Contains(testsResponse.Body.String(), `"result"`) {
		t.Fatalf("assessment catalog exposed stored results: %s", testsResponse.Body)
	}
	selectionResponse := callProtected(http.MethodPost, "/api/game/tests", `{"test_id":"mmpi"}`)
	if selectionResponse.Code != http.StatusCreated {
		t.Fatalf("assessment selection status = %d, body = %s", selectionResponse.Code, selectionResponse.Body)
	}
	duplicateSelectionResponse := callProtected(http.MethodPost, "/api/game/tests", `{"test_id":"mmpi"}`)
	if duplicateSelectionResponse.Code != http.StatusConflict {
		t.Fatalf("duplicate assessment selection status = %d, body = %s", duplicateSelectionResponse.Code, duplicateSelectionResponse.Body)
	}
	endingResponse := callProtected(http.MethodPost, "/api/game/ending", "")
	if endingResponse.Code != http.StatusOK {
		t.Fatalf("start ending status = %d, body = %s", endingResponse.Code, endingResponse.Body)
	}
	var endingResult struct {
		Choices []nodeResponse `json:"choices"`
	}
	if err := json.Unmarshal(endingResponse.Body.Bytes(), &endingResult); err != nil {
		t.Fatal(err)
	}
	if len(endingResult.Choices) != 1 || endingResult.Choices[0].ID != 6 {
		t.Fatalf("ending choices = %#v", endingResult.Choices)
	}
	for _, choiceID := range []int64{6, 8} {
		endingMoveResponse := callProtected(http.MethodPost, "/api/game/move",
			`{"choice":`+strconv.FormatInt(choiceID, 10)+`}`)
		if endingMoveResponse.Code != http.StatusOK {
			t.Fatalf("ending move status = %d, body = %s", endingMoveResponse.Code, endingMoveResponse.Body)
		}
		var phaseResult struct {
			Phase string `json:"phase"`
		}
		if err := json.Unmarshal(endingMoveResponse.Body.Bytes(), &phaseResult); err != nil {
			t.Fatal(err)
		}
		expectedPhase := "ending"
		if choiceID == 8 {
			expectedPhase = "diagnosis"
		}
		if phaseResult.Phase != expectedPhase {
			t.Fatalf("ending move phase = %q, want %q", phaseResult.Phase, expectedPhase)
		}
	}
	diagnosesResponse := callProtected(http.MethodGet, "/api/game/diagnoses", "")
	if diagnosesResponse.Code != http.StatusOK {
		t.Fatalf("diagnoses status = %d, body = %s", diagnosesResponse.Code, diagnosesResponse.Body)
	}
	var diagnosesResult struct {
		Diagnoses []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"diagnoses"`
	}
	if err := json.Unmarshal(diagnosesResponse.Body.Bytes(), &diagnosesResult); err != nil {
		t.Fatal(err)
	}
	if len(diagnosesResult.Diagnoses) != 1 || diagnosesResult.Diagnoses[0].ID != "schizophrenic-symptom-complex" {
		t.Fatalf("available diagnoses = %#v", diagnosesResult.Diagnoses)
	}
	diagnosisResponse := callProtected(http.MethodPost, "/api/game/diagnosis",
		`{"diagnosis_id":"schizophrenic-symptom-complex"}`)
	if diagnosisResponse.Code != http.StatusOK {
		t.Fatalf("diagnosis selection status = %d, body = %s", diagnosisResponse.Code, diagnosisResponse.Body)
	}

	historyResponse := callProtected(http.MethodGet, "/api/dialogs", "")
	if historyResponse.Code != http.StatusOK {
		t.Fatalf("history status = %d, body = %s", historyResponse.Code, historyResponse.Body)
	}
	var historyResult struct {
		Dialogs []domain.Dialog `json:"dialogs"`
	}
	if err := json.Unmarshal(historyResponse.Body.Bytes(), &historyResult); err != nil {
		t.Fatal(err)
	}
	if len(historyResult.Dialogs) != 1 {
		t.Fatalf("history entries = %d, want one", len(historyResult.Dialogs))
	}
	if historyResult.Dialogs[0].DiagnosisID != "schizophrenic-symptom-complex" {
		t.Fatalf("saved diagnosis = %q", historyResult.Dialogs[0].DiagnosisID)
	}
	detailResponse := callProtected(http.MethodGet,
		"/api/dialogs/"+strconv.FormatInt(historyResult.Dialogs[0].ID, 10), "")
	if detailResponse.Code != http.StatusOK {
		t.Fatalf("dialog detail status = %d, body = %s", detailResponse.Code, detailResponse.Body)
	}
	var detailResult struct {
		Dialog domain.Dialog `json:"dialog"`
	}
	if err := json.Unmarshal(detailResponse.Body.Bytes(), &detailResult); err != nil {
		t.Fatal(err)
	}
	if len(detailResult.Dialog.Messages) != 6 ||
		detailResult.Dialog.Messages[0].Content != "Player prompt" ||
		detailResult.Dialog.Messages[1].Content != "NPC answer" ||
		detailResult.Dialog.Messages[2].Content != "Ending prompt" ||
		detailResult.Dialog.Messages[3].Content != "Ending answer" ||
		detailResult.Dialog.Messages[4].Content != "Final prompt" ||
		detailResult.Dialog.Messages[5].Content != "Final answer" {
		t.Fatalf("saved dialog messages = %#v", detailResult.Dialog.Messages)
	}
	if detailResult.Dialog.SymptomComplexTitle != "Шизофренический симптомокомплекс" {
		t.Fatalf("dialog symptom complex title = %q", detailResult.Dialog.SymptomComplexTitle)
	}
	if detailResult.Dialog.DiagnosisTitle != "Шизофренический симптомокомплекс" {
		t.Fatalf("dialog diagnosis title = %q", detailResult.Dialog.DiagnosisTitle)
	}
	if len(detailResult.Dialog.Tests) != 1 || detailResult.Dialog.Tests[0].ID != "mmpi" {
		t.Fatalf("saved dialog tests = %#v, want the selected MMPI test", detailResult.Dialog.Tests)
	}
	var storedResult, expectedResult any
	if err := json.Unmarshal(detailResult.Dialog.Tests[0].Result, &storedResult); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(testResult, &expectedResult); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(storedResult, expectedResult) {
		t.Fatalf("saved dialog tests = %#v, want the selected test and decrypted result", detailResult.Dialog.Tests)
	}
}
