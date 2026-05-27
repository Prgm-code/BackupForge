package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"backup-forge-orchestrator/internal/auth"
	"backup-forge-orchestrator/internal/db"
	"backup-forge-orchestrator/internal/dockerexec"
	"backup-forge-orchestrator/internal/events"
	"backup-forge-orchestrator/internal/jobs"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestSessionsDTOUsesSnakeCaseAndHidesTokenHash(t *testing.T) {
	gdb := openAPITestDB(t)
	srv := authTestServer(gdb)
	user := createAuthTestUser(t, gdb, db.RoleAdmin)
	cookie := createAuthTestSession(t, srv, user)

	req := authTestRequest(http.MethodGet, "/api/auth/sessions?scope=mine", nil, cookie)
	rec := httptest.NewRecorder()
	NewRouter(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body) != 1 {
		t.Fatalf("expected one session, got %d", len(body))
	}
	if _, ok := body[0]["token_hash"]; ok {
		t.Fatal("session response exposed token_hash")
	}
	for _, key := range []string{"user_agent", "ip_address", "created_at", "last_seen_at", "expires_at", "current"} {
		if _, ok := body[0][key]; !ok {
			t.Fatalf("expected key %q in session DTO: %#v", key, body[0])
		}
	}
}

func TestCreateDeploymentRejectsUnsafeConvexURL(t *testing.T) {
	gdb := openAPITestDB(t)
	srv := authTestServer(gdb)
	user := createAuthTestUser(t, gdb, db.RoleAdmin)
	cookie := createAuthTestSession(t, srv, user)
	project := createAPITestProject(t, gdb)

	req := authTestRequest(http.MethodPost, "/api/deployments", map[string]any{
		"project_id":           project.ID,
		"name":                 "Production",
		"convex_url":           "http://127.0.0.1:3210",
		"convex_admin_key":     "admin-key",
		"include_file_storage": false,
	}, cookie)
	rec := httptest.NewRecorder()
	NewRouter(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected unsafe convex_url to be rejected, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateSelfHostedDeploymentRequiresAdminKey(t *testing.T) {
	gdb := openAPITestDB(t)
	srv := authTestServer(gdb)
	user := createAuthTestUser(t, gdb, db.RoleAdmin)
	cookie := createAuthTestSession(t, srv, user)
	project := createAPITestProject(t, gdb)

	req := authTestRequest(http.MethodPost, "/api/deployments", map[string]any{
		"project_id": project.ID,
		"name":       "Production",
		"kind":       "self_hosted",
		"convex_url": "https://backend.example.com",
	}, cookie)
	rec := httptest.NewRecorder()
	NewRouter(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected missing admin key to be rejected, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestUpdateDeploymentAllowsChangingEditableFields(t *testing.T) {
	gdb := openAPITestDB(t)
	srv := authTestServer(gdb)
	user := createAuthTestUser(t, gdb, db.RoleAdmin)
	cookie := createAuthTestSession(t, srv, user)
	originalProject := createAPITestProject(t, gdb)
	nextProject := createAPITestProject(t, gdb)
	deployment := createAPITestDeployment(t, gdb, originalProject.ID)

	req := authTestRequest(http.MethodPatch, "/api/deployments/"+deployment.ID, map[string]any{
		"project_id":           nextProject.ID,
		"name":                 "Renamed deployment",
		"kind":                 "convex_cloud",
		"convex_url":           "https://backend.example.com",
		"include_file_storage": true,
	}, cookie)
	rec := httptest.NewRecorder()
	NewRouter(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body["project_id"] != nextProject.ID {
		t.Fatalf("expected project_id %q, got %#v", nextProject.ID, body["project_id"])
	}
	if body["name"] != "Renamed deployment" || body["kind"] != "convex_cloud" || body["include_file_storage"] != true {
		t.Fatalf("response did not include edited fields: %#v", body)
	}
}

func TestRBACForViewerOperatorAndAdmin(t *testing.T) {
	gdb := openAPITestDB(t)
	srv := authTestServer(gdb)
	project := createAPITestProject(t, gdb)
	deployment := createAPITestDeployment(t, gdb, project.ID)
	viewer := createAuthTestUser(t, gdb, db.RoleViewer)
	operator := createAuthTestUser(t, gdb, db.RoleOperator)
	admin := createAuthTestUser(t, gdb, db.RoleAdmin)

	tests := []struct {
		name   string
		user   db.User
		method string
		path   string
		body   any
		status int
	}{
		{
			name:   "viewer cannot create project",
			user:   viewer,
			method: http.MethodPost,
			path:   "/api/projects",
			body:   map[string]string{"Name": "Denied"},
			status: http.StatusForbidden,
		},
		{
			name:   "viewer cannot download",
			user:   viewer,
			method: http.MethodGet,
			path:   "/api/backups/missing/download-url",
			status: http.StatusForbidden,
		},
		{
			name:   "operator cannot list users",
			user:   operator,
			method: http.MethodGet,
			path:   "/api/users",
			status: http.StatusForbidden,
		},
		{
			name:   "operator can create backup",
			user:   operator,
			method: http.MethodPost,
			path:   "/api/deployments/" + deployment.ID + "/backups",
			status: http.StatusCreated,
		},
		{
			name:   "admin can list users",
			user:   admin,
			method: http.MethodGet,
			path:   "/api/users",
			status: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cookie := createAuthTestSession(t, srv, tt.user)
			req := authTestRequest(tt.method, tt.path, tt.body, cookie)
			rec := httptest.NewRecorder()
			NewRouter(srv).ServeHTTP(rec, req)
			if rec.Code != tt.status {
				t.Fatalf("expected status %d, got %d: %s", tt.status, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestAdminUserLifecycleAndLastAdminProtection(t *testing.T) {
	gdb := openAPITestDB(t)
	srv := authTestServer(gdb)
	admin := createAuthTestUser(t, gdb, db.RoleAdmin)
	cookie := createAuthTestSession(t, srv, admin)

	createReq := map[string]string{
		"email":    "operator@example.com",
		"password": "new-password",
		"role":     db.RoleOperator,
	}
	req := authTestRequest(http.MethodPost, "/api/users", createReq, cookie)
	rec := httptest.NewRecorder()
	NewRouter(srv).ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected create status 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var created db.User
	if err := gdb.First(&created, "email = ?", "operator@example.com").Error; err != nil {
		t.Fatalf("load created user: %v", err)
	}

	req = authTestRequest(http.MethodPost, "/api/users/"+created.ID+"/disable", nil, cookie)
	rec = httptest.NewRecorder()
	NewRouter(srv).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected disable status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var disabled db.User
	if err := gdb.First(&disabled, "id = ?", created.ID).Error; err != nil {
		t.Fatalf("load disabled user: %v", err)
	}
	if disabled.DisabledAt == nil {
		t.Fatal("expected disabled_at to be set")
	}

	req = authTestRequest(http.MethodPatch, "/api/users/"+admin.ID, map[string]string{"role": db.RoleViewer}, cookie)
	rec = httptest.NewRecorder()
	NewRouter(srv).ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected last admin protection status 409, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestChangePasswordRevokesOtherSessions(t *testing.T) {
	gdb := openAPITestDB(t)
	srv := authTestServer(gdb)
	user := createAuthTestUser(t, gdb, db.RoleAdmin)
	cookie := createAuthTestSession(t, srv, user)
	_ = createAuthTestSession(t, srv, user)

	req := authTestRequest(http.MethodPost, "/api/auth/password", map[string]string{
		"current_password": "password-123",
		"new_password":     "password-456",
	}, cookie)
	rec := httptest.NewRecorder()
	NewRouter(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var revoked int64
	if err := gdb.Model(&db.Session{}).Where("user_id = ? AND revoked_at IS NOT NULL", user.ID).Count(&revoked).Error; err != nil {
		t.Fatalf("count revoked sessions: %v", err)
	}
	if revoked != 1 {
		t.Fatalf("expected one revoked session, got %d", revoked)
	}
}

func TestJSONMutationsRequireContentType(t *testing.T) {
	gdb := openAPITestDB(t)
	srv := authTestServer(gdb)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"email":"user@example.com","password":"password-123"}`))
	req.Header.Set("Origin", "http://localhost:3000")
	rec := httptest.NewRecorder()
	NewRouter(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("expected status 415, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestJSONBodyLimitReturnsRequestTooLarge(t *testing.T) {
	gdb := openAPITestDB(t)
	srv := authTestServer(gdb)
	srv.Cfg.JSONBodyLimitBytes = 16

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"email":"user@example.com","password":"password-123"}`))
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	NewRouter(srv).ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected status 413, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestLoginRateLimitByEmail(t *testing.T) {
	gdb := openAPITestDB(t)
	srv := authTestServer(gdb)
	srv.Cfg.AuthIPRateLimitPerMinute = 100
	srv.Cfg.AuthEmailRateLimitPerMinute = 1
	srv.Cfg.RateLimitProgressiveBaseSeconds = 1
	user := createAuthTestUser(t, gdb, db.RoleAdmin)
	router := NewRouter(srv)

	for i := 0; i < 2; i++ {
		req := authTestRequest(http.MethodPost, "/api/auth/login", map[string]string{
			"email":    user.Email,
			"password": "wrong-password",
		}, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if i == 0 && rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected first login attempt to reach auth, got %d: %s", rec.Code, rec.Body.String())
		}
		if i == 1 {
			if rec.Code != http.StatusTooManyRequests {
				t.Fatalf("expected second login attempt to be rate limited, got %d: %s", rec.Code, rec.Body.String())
			}
			if rec.Header().Get("Retry-After") == "" {
				t.Fatal("expected Retry-After header")
			}
		}
	}
}

func authTestServer(gdb *gorm.DB) *Server {
	cfg := apiTestConfig()
	cfg.SessionCookieName = "backup_session"
	cfg.SessionTTL = time.Hour
	cfg.AllowedOrigins = map[string]struct{}{"http://localhost:3000": {}}
	authSvc := auth.Service{DB: gdb, Cfg: cfg}
	broker := events.NewBroker()
	return &Server{
		DB:     gdb,
		Cfg:    cfg,
		Auth:   authSvc,
		Events: broker,
		Jobs: jobs.Service{
			DB:     gdb,
			Cfg:    cfg,
			Docker: &dockerexec.MockExecutor{},
			Events: broker,
		},
	}
}

func createAuthTestUser(t *testing.T, gdb *gorm.DB, role string) db.User {
	t.Helper()
	hash, err := auth.HashPassword("password-123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	now := time.Now().UTC()
	user := db.User{
		ID:           uuid.NewString(),
		Email:        uuid.NewString() + "@example.com",
		PasswordHash: &hash,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := gdb.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	return user
}

func createAuthTestSession(t *testing.T, srv *Server, user db.User) *http.Cookie {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("User-Agent", "BackupForge Test")
	token, _, err := srv.Auth.CreateSession(req, user)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	return &http.Cookie{Name: srv.Cfg.SessionCookieName, Value: token}
}

func authTestRequest(method, path string, body any, cookie *http.Cookie) *http.Request {
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		payload, _ := json.Marshal(body)
		reader = bytes.NewReader(payload)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	return req
}
