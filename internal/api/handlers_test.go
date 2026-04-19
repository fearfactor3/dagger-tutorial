package api_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/fearfactor3/dagger-tutorial/internal/api"
)

func newTestHandlers() *api.Handlers {
	return api.New(
		slog.New(slog.NewTextHandler(os.Stderr, nil)),
		api.BuildInfo{Version: "v1.2.3", BuildTime: "2026-04-17T00:00:00Z", GitCommit: "abc123"},
	)
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestHandlers().Health(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}

	var body struct {
		Status string `json:"status"`
		Time   string `json:"time"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Status != "ok" {
		t.Errorf("want status=ok, got %q", body.Status)
	}
	if body.Time == "" {
		t.Error("time field is empty")
	}
}

func TestVersion(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want string
	}{
		{"version", "version", "v1.2.3"},
		{"build_time", "build_time", "2026-04-17T00:00:00Z"},
		{"git_commit", "git_commit", "abc123"},
	}

	rec := httptest.NewRecorder()
	newTestHandlers().Version(rec, httptest.NewRequest(http.MethodGet, "/version", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := body[tt.key]; got != tt.want {
				t.Errorf("want %q, got %q", tt.want, got)
			}
		})
	}
}

func TestInfo(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestHandlers().Info(rec, httptest.NewRequest(http.MethodGet, "/info", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["app"] != "dagger-tutorial" {
		t.Errorf("want app=dagger-tutorial, got %q", body["app"])
	}
	if body["go"] == "" {
		t.Error("go field is empty")
	}
}
