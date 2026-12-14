package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/qamqor/backend/internal/auth"
	"github.com/qamqor/backend/internal/config"
	"github.com/qamqor/backend/internal/db"
	"github.com/qamqor/backend/internal/repository"
	"github.com/qamqor/backend/internal/router"
	"github.com/qamqor/backend/internal/service"
	"github.com/qamqor/backend/migrations"
)

type testServer struct {
	*httptest.Server
	t *testing.T
}

func setupServer(t *testing.T) *testServer {
	t.Helper()

	dbCfg := config.DBConfig{
		Host:     envOr("DB_HOST", "localhost"),
		Port:     envOr("DB_PORT", "5432"),
		User:     envOr("DB_USER", "qamqor"),
		Password: envOr("DB_PASSWORD", "qamqor_dev_password"),
		Name:     envOr("INTEGRATION_DB_NAME", "qamqor_integration"),
		SSLMode:  envOr("DB_SSLMODE", "disable"),
	}

	adminConn, err := sqlx.Connect("pgx", config.DBConfig{
		Host: dbCfg.Host, Port: dbCfg.Port, User: dbCfg.User, Password: dbCfg.Password,
		Name: "postgres", SSLMode: dbCfg.SSLMode,
	}.DSN())
	if err != nil {
		t.Skipf("skipping integration test: cannot reach Postgres at %s:%s (%v) - start it via `docker compose up -d db` or a local Postgres, see README", dbCfg.Host, dbCfg.Port, err)
	}
	defer adminConn.Close()

	if _, err := adminConn.Exec(fmt.Sprintf(`CREATE DATABASE %q`, dbCfg.Name)); err != nil {

		_ = err
	}

	conn, err := db.New(dbCfg)
	if err != nil {
		t.Fatalf("connecting to integration database: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	if _, err := conn.Exec(`DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatalf("resetting schema: %v", err)
	}
	if err := db.Migrate(dbCfg, migrations.FS, "."); err != nil {
		t.Fatalf("running migrations: %v", err)
	}

	cfg := &config.Config{
		Env: "test",
		JWT: config.JWTConfig{
			AccessSecret:  "integration-test-access-secret",
			RefreshSecret: "integration-test-refresh-secret",
			AccessTTL:     15 * time.Minute,
			RefreshTTL:    7 * 24 * time.Hour,
		},
		CORS:    config.CORSConfig{AllowedOrigins: []string{"http://localhost:5173"}},
		Storage: config.StorageConfig{DocumentsDir: t.TempDir(), MaxUploadMB: 20},
	}

	usersRepo := repository.NewUsersRepo(conn)
	tokensRepo := repository.NewRefreshTokensRepo(conn)
	casesRepo := repository.NewCasesRepo(conn)
	eventsRepo := repository.NewCaseEventsRepo(conn)
	docsRepo := repository.NewDocumentsRepo(conn)
	categoriesRepo := repository.NewCategoriesRepo(conn)
	intakeRepo := repository.NewAIIntakeRepo(conn)
	gapsRepo := repository.NewCaseGapsRepo(conn)
	auditRepo := repository.NewAuditRepo(conn)
	messagesRepo := repository.NewCaseMessagesRepo(conn)
	tasksRepo := repository.NewCaseTasksRepo(conn)

	tm := auth.NewTokenManager(cfg.JWT)
	aiEngine := service.NewMockAIEngine()
	authService := service.NewAuthService(usersRepo, tokensRepo, auditRepo, tm)
	caseService := service.NewCaseService(casesRepo, eventsRepo, gapsRepo, intakeRepo, docsRepo, categoriesRepo, usersRepo, auditRepo, aiEngine)
	docService := service.NewDocumentService(docsRepo, caseService, cfg.Storage, aiEngine)
	messageService := service.NewMessageService(messagesRepo)
	taskService := service.NewTaskService(tasksRepo)
	adminService := service.NewAdminService(usersRepo, casesRepo, auditRepo)

	r := router.New(router.Dependencies{
		DB: conn, Config: cfg, TM: tm,
		Users: usersRepo, Auth: authService, Cases: caseService, Docs: docService,
		Messages: messageService, Tasks: taskService, Admin: adminService,
	})

	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return &testServer{Server: srv, t: t}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func (ts *testServer) request(method, path, bearer string, body any) (status int, envelope map[string]any) {
	ts.t.Helper()

	var reader *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			ts.t.Fatalf("marshaling request body: %v", err)
		}
		reader = bytes.NewReader(b)
	} else {
		reader = bytes.NewReader(nil)
	}

	req, err := http.NewRequest(method, ts.Server.URL+path, reader)
	if err != nil {
		ts.t.Fatalf("building request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}

	resp, err := ts.Server.Client().Do(req)
	if err != nil {
		ts.t.Fatalf("performing request: %v", err)
	}
	defer resp.Body.Close()

	envelope = map[string]any{}
	if resp.ContentLength != 0 {
		_ = json.NewDecoder(resp.Body).Decode(&envelope)
	}
	return resp.StatusCode, envelope
}

func data(env map[string]any) map[string]any {
	d, _ := env["data"].(map[string]any)
	return d
}

func registerAndLogin(t *testing.T, ts *testServer, email, role string) (userID, accessToken string) {
	t.Helper()
	status, env := ts.request(http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"email":     email,
		"password":  "Password12345!",
		"full_name": "Integration Test User",
		"role":      role,
	})
	if status != http.StatusCreated {
		t.Fatalf("register(%s, %s): expected 201, got %d: %+v", email, role, status, env)
	}
	d := data(env)
	user, _ := d["user"].(map[string]any)
	tokens, _ := d["tokens"].(map[string]any)
	return user["id"].(string), tokens["access_token"].(string)
}

func TestAuthFlow_RegisterLoginMe(t *testing.T) {
	ts := setupServer(t)

	_, accessToken := registerAndLogin(t, ts, "client1@qamqor.test", "client")

	status, env := ts.request(http.MethodGet, "/api/v1/me", accessToken, nil)
	if status != http.StatusOK {
		t.Fatalf("GET /me: expected 200, got %d: %+v", status, env)
	}
	if email := data(env)["email"]; email != "client1@qamqor.test" {
		t.Errorf("expected /me to return the registered email, got %v", email)
	}

	status, env = ts.request(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email": "client1@qamqor.test", "password": "Password12345!",
	})
	if status != http.StatusOK {
		t.Fatalf("login: expected 200, got %d: %+v", status, env)
	}
	if tokens, _ := data(env)["tokens"].(map[string]any); tokens["access_token"] == "" {
		t.Errorf("expected login to return a non-empty access token")
	}
}

func TestAuthFlow_DuplicateEmailIsRejected(t *testing.T) {
	ts := setupServer(t)
	registerAndLogin(t, ts, "dupe@qamqor.test", "client")

	status, env := ts.request(http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"email": "dupe@qamqor.test", "password": "Password12345!",
		"full_name": "Someone Else", "role": "client",
	})
	if status != http.StatusConflict {
		t.Fatalf("expected 409 for a duplicate email, got %d: %+v", status, env)
	}
}

func TestAuthFlow_WrongPasswordIsRejected(t *testing.T) {
	ts := setupServer(t)
	registerAndLogin(t, ts, "wrongpass@qamqor.test", "client")

	status, _ := ts.request(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email": "wrongpass@qamqor.test", "password": "not-the-password",
	})
	if status != http.StatusUnauthorized {
		t.Fatalf("expected 401 for a wrong password, got %d", status)
	}
}

func TestAuthFlow_ProtectedRouteRejectsMissingOrBadToken(t *testing.T) {
	ts := setupServer(t)

	if status, _ := ts.request(http.MethodGet, "/api/v1/me", "", nil); status != http.StatusUnauthorized {
		t.Errorf("expected 401 with no token, got %d", status)
	}
	if status, _ := ts.request(http.MethodGet, "/api/v1/me", "not-a-real-token", nil); status != http.StatusUnauthorized {
		t.Errorf("expected 401 with a garbage token, got %d", status)
	}
}

func TestAuthFlow_SelfRegistrationCannotCreateAdmin(t *testing.T) {
	ts := setupServer(t)
	status, env := ts.request(http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"email": "wannabe-admin@qamqor.test", "password": "Password12345!",
		"full_name": "Wannabe Admin", "role": "admin",
	})
	if status != http.StatusBadRequest {
		t.Fatalf("expected self-registration as admin to be rejected with 400, got %d: %+v", status, env)
	}
}

func TestCaseLifecycle_ClientCreatesSubmitsLawyerClaims(t *testing.T) {
	ts := setupServer(t)

	_, clientToken := registerAndLogin(t, ts, "client2@qamqor.test", "client")
	_, lawyerToken := registerAndLogin(t, ts, "lawyer2@qamqor.test", "lawyer")

	status, env := ts.request(http.MethodPost, "/api/v1/cases", clientToken, map[string]any{
		"title":       "Незаконное увольнение",
		"description": "Меня уволили 15.01.2025 без приказа, работодатель не платит зарплату.",
	})
	if status != http.StatusCreated {
		t.Fatalf("create case: expected 201, got %d: %+v", status, env)
	}
	caseID, _ := data(env)["id"].(string)
	if caseID == "" {
		t.Fatalf("expected a case id in the create response, got %+v", env)
	}
	if cat := data(env)["category"]; cat == "" || cat == nil {
		t.Errorf("expected the AI engine to assign a category, got %v", cat)
	}

	status, env = ts.request(http.MethodGet, "/api/v1/cases?pool=true", lawyerToken, nil)
	if status != http.StatusOK {
		t.Fatalf("list pool: expected 200, got %d: %+v", status, env)
	}
	if containsCaseID(env, caseID) {
		t.Errorf("a draft case must not appear in the lawyer pool before submission")
	}

	status, _ = ts.request(http.MethodPost, "/api/v1/cases/"+caseID+"/submit", clientToken, map[string]any{})
	if status != http.StatusNoContent {
		t.Fatalf("submit case: expected 204, got %d", status)
	}

	status, env = ts.request(http.MethodGet, "/api/v1/cases?pool=true", lawyerToken, nil)
	if status != http.StatusOK {
		t.Fatalf("list pool after submit: expected 200, got %d: %+v", status, env)
	}
	if !containsCaseID(env, caseID) {
		t.Errorf("expected the submitted case to appear in the lawyer pool")
	}

	status, _ = ts.request(http.MethodPost, "/api/v1/cases/"+caseID+"/claim", clientToken, nil)
	if status != http.StatusForbidden {
		t.Errorf("expected 403 when a client tries to claim a case, got %d", status)
	}

	status, _ = ts.request(http.MethodPost, "/api/v1/cases/"+caseID+"/claim", lawyerToken, nil)
	if status != http.StatusNoContent {
		t.Fatalf("claim case: expected 204, got %d", status)
	}

	status, env = ts.request(http.MethodGet, "/api/v1/cases?pool=true", lawyerToken, nil)
	if status != http.StatusOK {
		t.Fatalf("list pool after claim: expected 200, got %d: %+v", status, env)
	}
	if containsCaseID(env, caseID) {
		t.Errorf("expected a claimed case to leave the shared pool")
	}

	status, env = ts.request(http.MethodGet, "/api/v1/cases", lawyerToken, nil)
	if status != http.StatusOK {
		t.Fatalf("list my cases: expected 200, got %d: %+v", status, env)
	}
	if !containsCaseID(env, caseID) {
		t.Errorf("expected the claimed case to appear in the lawyer's own case list")
	}

	_, otherLawyerToken := registerAndLogin(t, ts, "lawyer2b@qamqor.test", "lawyer")
	status, _ = ts.request(http.MethodPost, "/api/v1/cases/"+caseID+"/claim", otherLawyerToken, nil)
	if status != http.StatusConflict {
		t.Errorf("expected 409 when claiming an already-assigned case, got %d", status)
	}

	status, env = ts.request(http.MethodGet, "/api/v1/cases/"+caseID+"/timeline", lawyerToken, nil)
	if status != http.StatusOK {
		t.Fatalf("timeline: expected 200, got %d: %+v", status, env)
	}
	events, _ := env["data"].([]any)
	if len(events) == 0 {
		t.Errorf("expected the AI engine to have extracted at least one dated event from the description")
	}
}

func TestCaseAccess_ClientCannotSeeAnotherClientsCase(t *testing.T) {
	ts := setupServer(t)

	_, clientAToken := registerAndLogin(t, ts, "clienta@qamqor.test", "client")
	_, clientBToken := registerAndLogin(t, ts, "clientb@qamqor.test", "client")

	_, env := ts.request(http.MethodPost, "/api/v1/cases", clientAToken, map[string]any{
		"title": "Дело клиента A", "description": "Какой-то спор с соседями по поводу шума.",
	})
	caseID, _ := data(env)["id"].(string)

	status, _ := ts.request(http.MethodGet, "/api/v1/cases/"+caseID, clientBToken, nil)
	if status != http.StatusForbidden {
		t.Errorf("expected 403 when a client tries to view another client's case, got %d", status)
	}

	status, _ = ts.request(http.MethodGet, "/api/v1/cases/"+caseID, clientAToken, nil)
	if status != http.StatusOK {
		t.Errorf("expected the owning client to be able to view their own case, got %d", status)
	}
}

func TestCaseList_SearchAndPagination(t *testing.T) {
	ts := setupServer(t)
	_, clientToken := registerAndLogin(t, ts, "searchclient@qamqor.test", "client")

	titles := []string{"Спор по зарплате", "Спор по аренде квартиры", "Развод и раздел имущества"}
	for _, title := range titles {
		status, env := ts.request(http.MethodPost, "/api/v1/cases", clientToken, map[string]any{
			"title": title, "description": "Описание дела для теста поиска и пагинации, минимум десять символов.",
		})
		if status != http.StatusCreated {
			t.Fatalf("create case %q: expected 201, got %d: %+v", title, status, env)
		}
	}

	status, env := ts.request(http.MethodGet, "/api/v1/cases?page=1&page_size=2", clientToken, nil)
	if status != http.StatusOK {
		t.Fatalf("list page 1: expected 200, got %d: %+v", status, env)
	}
	rows, _ := env["data"].([]any)
	if len(rows) != 2 {
		t.Errorf("expected page_size=2 to return exactly 2 rows, got %d", len(rows))
	}
	meta, _ := env["meta"].(map[string]any)
	if meta == nil {
		t.Fatalf("expected pagination meta in the response")
	}
	if totalItems, _ := meta["total_items"].(float64); totalItems != float64(len(titles)) {
		t.Errorf("expected total_items=%d, got %v", len(titles), meta["total_items"])
	}

	status, env = ts.request(http.MethodGet, "/api/v1/cases?search=аренды", clientToken, nil)
	if status != http.StatusOK {
		t.Fatalf("search: expected 200, got %d: %+v", status, env)
	}
	rows, _ = env["data"].([]any)
	if len(rows) != 1 {
		t.Fatalf("expected exactly 1 full-text search match for 'аренды', got %d", len(rows))
	}
}

func containsCaseID(env map[string]any, caseID string) bool {
	rows, _ := env["data"].([]any)
	for _, row := range rows {
		m, ok := row.(map[string]any)
		if ok && m["id"] == caseID {
			return true
		}
	}
	return false
}

func TestAdmin_NonAdminCannotListUsers(t *testing.T) {
	ts := setupServer(t)
	_, clientToken := registerAndLogin(t, ts, "notadmin@qamqor.test", "client")

	status, _ := ts.request(http.MethodGet, "/api/v1/admin/users", clientToken, nil)
	if status != http.StatusForbidden {
		t.Errorf("expected 403 for a non-admin listing users, got %d", status)
	}
}
