// Package api implements the HTTP handlers for the dagger-tutorial service.
package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"time"
)

// BuildInfo holds version metadata injected at compile time via -ldflags.
type BuildInfo struct {
	Version   string
	BuildTime string
	GitCommit string
}

// Handlers holds shared dependencies for all HTTP handlers.
type Handlers struct {
	logger    *slog.Logger
	buildInfo BuildInfo
}

// New returns a Handlers ready to register on an http.ServeMux.
func New(logger *slog.Logger, info BuildInfo) *Handlers {
	return &Handlers{logger: logger, buildInfo: info}
}

type healthResponse struct {
	Status string `json:"status"`
	Time   string `json:"time"`
}

type versionResponse struct {
	Version   string `json:"version"`
	BuildTime string `json:"build_time"`
	GitCommit string `json:"git_commit"`
}

type infoResponse struct {
	App      string `json:"app"`
	Hostname string `json:"hostname"`
	Go       string `json:"go"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
}

// Health handles GET /health.
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, healthResponse{
		Status: "ok",
		Time:   time.Now().UTC().Format(time.RFC3339),
	})
}

// Version handles GET /version.
func (h *Handlers) Version(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, versionResponse{
		Version:   h.buildInfo.Version,
		BuildTime: h.buildInfo.BuildTime,
		GitCommit: h.buildInfo.GitCommit,
	})
}

// Info handles GET /info.
func (h *Handlers) Info(w http.ResponseWriter, r *http.Request) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	h.writeJSON(w, http.StatusOK, infoResponse{
		App:      "dagger-tutorial",
		Hostname: hostname,
		Go:       runtime.Version(),
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
	})
}

// writeJSON encodes v as JSON. Content-Type must be set before WriteHeader
// or it is silently dropped on non-200 responses.
func (h *Handlers) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		h.logger.Error("encode response", "error", err)
	}
}
