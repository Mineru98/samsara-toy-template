package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/application"
	"github.com/Mineru98/samsara-toy/apps/backend/internal/infrastructure/sqlite"
	httpapi "github.com/Mineru98/samsara-toy/apps/backend/internal/interfaces/http"
)

func newTestServer(t *testing.T) (*httptest.Server, func()) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "http.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}

	boardRepo := sqlite.NewBoardRepository(db)
	colRepo := sqlite.NewColumnRepository(db)
	cardRepo := sqlite.NewCardRepository(db)

	engine, _ := httpapi.NewRouter(
		httpapi.Config{
			AllowedOrigins: []string{"http://localhost:5173"},
			ServerURL:      "http://localhost:8080",
			ReleaseMode:    true,
			EnableLogger:   false,
		},
		application.NewBoardService(boardRepo, colRepo, cardRepo),
		application.NewColumnService(colRepo),
		application.NewCardService(cardRepo),
	)

	srv := httptest.NewServer(engine)
	return srv, func() {
		srv.Close()
		_ = db.Close()
	}
}

func doJSON(t *testing.T, method, url string, payload any) (*http.Response, []byte) {
	t.Helper()
	var bodyReader *bytes.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal request: %v", err)
		}
		bodyReader = bytes.NewReader(raw)
	} else {
		bodyReader = bytes.NewReader(nil)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("http %s %s failed: %v", method, url, err)
	}
	defer resp.Body.Close()

	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	return resp, buf.Bytes()
}

func TestFullCRUDLifecycleAndErrors(t *testing.T) {
	srv, cleanup := newTestServer(t)
	defer cleanup()

	resp, raw := doJSON(t, http.MethodPost, srv.URL+"/boards", map[string]any{
		"title":       "Demo Sprint",
		"description": "End-to-end HTTP verification",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 creating board, got %d: %s", resp.StatusCode, raw)
	}
	var createdBoard httpapi.BoardDetailResponse
	if err := json.Unmarshal(raw, &createdBoard); err != nil {
		t.Fatalf("unmarshal created board: %v", err)
	}

	resp, raw = doJSON(t, http.MethodGet, srv.URL+"/boards?q=Demo", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 listing boards, got %d: %s", resp.StatusCode, raw)
	}
	var listResp httpapi.ListBoardsBody
	if err := json.Unmarshal(raw, &listResp); err != nil {
		t.Fatalf("unmarshal board list: %v", err)
	}
	if len(listResp.Items) != 1 || listResp.Items[0].ID != createdBoard.ID {
		t.Fatalf("unexpected filtered board list: %+v", listResp.Items)
	}

	resp, raw = doJSON(t, http.MethodPost, srv.URL+"/boards/"+createdBoard.ID+"/columns", map[string]any{
		"title": "To Do",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 creating To Do column, got %d: %s", resp.StatusCode, raw)
	}
	var todoCol httpapi.ColumnResponse
	_ = json.Unmarshal(raw, &todoCol)

	resp, raw = doJSON(t, http.MethodPost, srv.URL+"/boards/"+createdBoard.ID+"/columns", map[string]any{
		"title": "to do",
	})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate column title, got %d: %s", resp.StatusCode, raw)
	}
	assertProblemDetails(t, resp, raw, http.StatusConflict, "COLUMN_TITLE_CONFLICT")

	resp, raw = doJSON(t, http.MethodPost, srv.URL+"/boards/"+createdBoard.ID+"/columns", map[string]any{
		"title": "In Progress",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 creating In Progress column, got %d: %s", resp.StatusCode, raw)
	}
	var doingCol httpapi.ColumnResponse
	_ = json.Unmarshal(raw, &doingCol)

	resp, raw = doJSON(t, http.MethodPost, srv.URL+"/columns/"+todoCol.ID+"/cards", map[string]any{
		"title":       "Ship OpenAPI spec",
		"description": "Verify examples and Problem Details",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 creating card, got %d: %s", resp.StatusCode, raw)
	}
	var card1 httpapi.CardResponse
	_ = json.Unmarshal(raw, &card1)

	resp, raw = doJSON(t, http.MethodPost, srv.URL+"/cards/"+card1.ID+"/move", map[string]any{
		"targetColumnId": doingCol.ID,
		"position":       0,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 moving card, got %d: %s", resp.StatusCode, raw)
	}
	var movedCard httpapi.CardResponse
	_ = json.Unmarshal(raw, &movedCard)
	if movedCard.ColumnID != doingCol.ID || movedCard.Position != 0 {
		t.Fatalf("unexpected moved card: %+v", movedCard)
	}

	resp, raw = doJSON(t, http.MethodPatch, srv.URL+"/cards/"+card1.ID, map[string]any{
		"title": "Shipped OpenAPI spec",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 patching card, got %d: %s", resp.StatusCode, raw)
	}

	resp, raw = doJSON(t, http.MethodPatch, srv.URL+"/columns/"+doingCol.ID, map[string]any{
		"title":    "Doing",
		"position": 0,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 patching column, got %d: %s", resp.StatusCode, raw)
	}

	resp, raw = doJSON(t, http.MethodPatch, srv.URL+"/boards/"+createdBoard.ID, map[string]any{
		"title": "Demo Sprint Updated",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 patching board, got %d: %s", resp.StatusCode, raw)
	}

	resp, raw = doJSON(t, http.MethodGet, srv.URL+"/boards/"+createdBoard.ID, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 getting board detail, got %d: %s", resp.StatusCode, raw)
	}
	var detail httpapi.BoardDetailResponse
	_ = json.Unmarshal(raw, &detail)
	if detail.Title != "Demo Sprint Updated" || len(detail.Columns) != 2 || detail.Columns[0].Title != "Doing" || len(detail.Columns[0].Cards) != 1 {
		t.Fatalf("unexpected board detail: %+v", detail)
	}

	resp, raw = doJSON(t, http.MethodPost, srv.URL+"/boards", map[string]any{"title": "   "})
	assertProblemDetails(t, resp, raw, http.StatusBadRequest, "TITLE_REQUIRED")

	resp, raw = doJSON(t, http.MethodPost, srv.URL+"/boards", map[string]any{})
	assertProblemDetails(t, resp, raw, http.StatusBadRequest, "VALIDATION_ERROR")

	resp, raw = doJSON(t, http.MethodGet, srv.URL+"/boards/does-not-exist", nil)
	assertProblemDetails(t, resp, raw, http.StatusNotFound, "BOARD_NOT_FOUND")

	resp, raw = doJSON(t, http.MethodGet, srv.URL+"/boards/%20", nil)
	problem := assertProblemDetails(t, resp, raw, http.StatusBadRequest, "INVALID_ID")
	if len(problem.Errors) == 0 || problem.Errors[0].Location != "path.boardId" {
		t.Fatalf("expected path.boardId error location, got %+v", problem.Errors)
	}

	resp, raw = doJSON(t, http.MethodDelete, srv.URL+"/cards/"+card1.ID, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 deleting card, got %d: %s", resp.StatusCode, raw)
	}

	resp, raw = doJSON(t, http.MethodDelete, srv.URL+"/columns/"+todoCol.ID, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 deleting column, got %d: %s", resp.StatusCode, raw)
	}

	resp, raw = doJSON(t, http.MethodDelete, srv.URL+"/boards/"+createdBoard.ID, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 deleting board, got %d: %s", resp.StatusCode, raw)
	}
}

func TestOpenAPISpecAndSwaggerDocs(t *testing.T) {
	srv, cleanup := newTestServer(t)
	defer cleanup()

	docsResp, docsBody := doJSON(t, http.MethodGet, srv.URL+"/docs", nil)
	if docsResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on /docs, got %d", docsResp.StatusCode)
	}
	if !strings.Contains(strings.ToLower(string(docsBody)), "swagger") {
		t.Fatalf("expected /docs to render Swagger UI, body prefix: %q", string(docsBody[:min(len(docsBody), 200)]))
	}

	specResp, specRaw := doJSON(t, http.MethodGet, srv.URL+"/openapi.json", nil)
	if specResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on /openapi.json, got %d", specResp.StatusCode)
	}

	var spec struct {
		Paths map[string]map[string]struct {
			Summary     string `json:"summary"`
			Description string `json:"description"`
			Responses   map[string]struct {
				Description string `json:"description"`
				Content     map[string]struct {
					Examples map[string]any `json:"examples"`
				} `json:"content"`
			} `json:"responses"`
		} `json:"paths"`
		Components struct {
			Schemas map[string]any `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(specRaw, &spec); err != nil {
		t.Fatalf("unmarshal openapi.json: %v", err)
	}

	if _, ok := spec.Components.Schemas["ProblemDetails"]; !ok {
		t.Fatal("expected ProblemDetails schema in components.schemas")
	}

	expectedOps := []struct {
		path    string
		method  string
		success string
		errors  []string
	}{
		{"/health", "get", "200", []string{"500"}},
		{"/boards", "get", "200", []string{"400", "500"}},
		{"/boards", "post", "201", []string{"400", "500"}},
		{"/boards/{boardId}", "get", "200", []string{"400", "404", "500"}},
		{"/boards/{boardId}", "patch", "200", []string{"400", "404", "500"}},
		{"/boards/{boardId}", "delete", "204", []string{"400", "404", "500"}},
		{"/boards/{boardId}/columns", "post", "201", []string{"400", "404", "409", "500"}},
		{"/columns/{columnId}", "patch", "200", []string{"400", "404", "409", "500"}},
		{"/columns/{columnId}", "delete", "204", []string{"400", "404", "500"}},
		{"/columns/{columnId}/cards", "post", "201", []string{"400", "404", "500"}},
		{"/cards/{cardId}", "patch", "200", []string{"400", "404", "500"}},
		{"/cards/{cardId}/move", "post", "200", []string{"400", "404", "409", "500"}},
		{"/cards/{cardId}", "delete", "204", []string{"400", "404", "500"}},
	}

	for _, tc := range expectedOps {
		methods, ok := spec.Paths[tc.path]
		if !ok {
			t.Fatalf("missing OpenAPI path %s", tc.path)
		}
		op, ok := methods[tc.method]
		if !ok {
			t.Fatalf("missing OpenAPI operation %s %s", tc.method, tc.path)
		}
		if op.Summary == "" || op.Description == "" {
			t.Fatalf("operation %s %s must have summary and description", tc.method, tc.path)
		}
		if _, ok := op.Responses[tc.success]; !ok {
			t.Fatalf("operation %s %s missing success status %s", tc.method, tc.path, tc.success)
		}
		for _, code := range tc.errors {
			errResp, ok := op.Responses[code]
			if !ok {
				t.Fatalf("operation %s %s missing error status %s", tc.method, tc.path, code)
			}
			problemMedia, ok := errResp.Content["application/problem+json"]
			if !ok || len(problemMedia.Examples) == 0 {
				t.Fatalf("operation %s %s status %s must document application/problem+json with examples", tc.method, tc.path, code)
			}
		}
	}
}

func assertProblemDetails(t *testing.T, resp *http.Response, raw []byte, wantStatus int, wantCode string) httpapi.ProblemDetails {
	t.Helper()
	if resp.StatusCode != wantStatus {
		t.Fatalf("expected HTTP status %d, got %d: %s", wantStatus, resp.StatusCode, raw)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/problem+json") {
		t.Fatalf("expected application/problem+json Content-Type, got %q", ct)
	}
	var problem httpapi.ProblemDetails
	if err := json.Unmarshal(raw, &problem); err != nil {
		t.Fatalf("unmarshal ProblemDetails: %v (body=%s)", err, raw)
	}
	if problem.Status != wantStatus || problem.Code != wantCode || problem.Type == "" || problem.Title == "" || problem.Detail == "" || problem.Instance == "" {
		t.Fatalf("unexpected ProblemDetails payload: %+v", problem)
	}
	return problem
}
