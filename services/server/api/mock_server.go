// Copyright (c) 2024 Nutanix Inc. All rights reserved.
// Access Pulse - Mock API Server for Demo

package api

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/saransh-pandey98/iam-access-pulse/services/server/analyzer"
	log "github.com/sirupsen/logrus"
)

// MockServer handles HTTP requests using mock data
type MockServer struct {
	engine       *analyzer.MockEngine
	cachedReport *analyzer.AnalysisReport
	cacheMutex   sync.RWMutex
	cacheExpiry  time.Time
	cacheTTL     time.Duration
}

// NewMockServer creates a new mock API server
func NewMockServer() *MockServer {
	return &MockServer{
		engine:   analyzer.NewMockEngine(),
		cacheTTL: 1 * time.Minute,
	}
}

// RegisterRoutes sets up the API routes for mock server
func (s *MockServer) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/analysis", s.handleCORS(s.handleAnalysis))
	mux.HandleFunc("/api/v1/analysis/summary", s.handleCORS(s.handleSummary))
	mux.HandleFunc("/api/v1/analysis/dormant", s.handleCORS(s.handleDormantAccounts))
	mux.HandleFunc("/api/v1/analysis/shadow-admins", s.handleCORS(s.handleShadowAdmins))
	mux.HandleFunc("/api/v1/analysis/over-privileged", s.handleCORS(s.handleOverPrivileged))
	mux.HandleFunc("/api/v1/analysis/high-risk", s.handleCORS(s.handleHighRisk))
	mux.HandleFunc("/api/v1/users", s.handleCORS(s.handleAllUsers))
	mux.HandleFunc("/api/v1/health", s.handleCORS(s.handleHealth))
	mux.HandleFunc("/", s.handleDashboard)
}

func (s *MockServer) handleCORS(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		handler(w, r)
	}
}

func (s *MockServer) getOrRefreshAnalysis() (*analyzer.AnalysisReport, error) {
	s.cacheMutex.RLock()
	if s.cachedReport != nil && time.Now().Before(s.cacheExpiry) {
		defer s.cacheMutex.RUnlock()
		return s.cachedReport, nil
	}
	s.cacheMutex.RUnlock()

	s.cacheMutex.Lock()
	defer s.cacheMutex.Unlock()

	if s.cachedReport != nil && time.Now().Before(s.cacheExpiry) {
		return s.cachedReport, nil
	}

	log.Info("Generating mock analysis data...")
	report, err := s.engine.RunFullAnalysis()
	if err != nil {
		return nil, err
	}

	s.cachedReport = report
	s.cacheExpiry = time.Now().Add(s.cacheTTL)
	return report, nil
}

func (s *MockServer) jsonResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (s *MockServer) errorResponse(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (s *MockServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.jsonResponse(w, map[string]interface{}{
		"status":    "healthy",
		"service":   "access-pulse",
		"mode":      "demo",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func (s *MockServer) handleAnalysis(w http.ResponseWriter, r *http.Request) {
	report, err := s.getOrRefreshAnalysis()
	if err != nil {
		s.errorResponse(w, "Failed to run analysis", http.StatusInternalServerError)
		return
	}
	s.jsonResponse(w, report)
}

func (s *MockServer) handleSummary(w http.ResponseWriter, r *http.Request) {
	report, err := s.getOrRefreshAnalysis()
	if err != nil {
		s.errorResponse(w, "Failed to run analysis", http.StatusInternalServerError)
		return
	}
	s.jsonResponse(w, report.Summary)
}

func (s *MockServer) handleDormantAccounts(w http.ResponseWriter, r *http.Request) {
	report, err := s.getOrRefreshAnalysis()
	if err != nil {
		s.errorResponse(w, "Failed to run analysis", http.StatusInternalServerError)
		return
	}
	s.jsonResponse(w, map[string]interface{}{
		"count":    len(report.DormantAccounts),
		"accounts": report.DormantAccounts,
	})
}

func (s *MockServer) handleShadowAdmins(w http.ResponseWriter, r *http.Request) {
	report, err := s.getOrRefreshAnalysis()
	if err != nil {
		s.errorResponse(w, "Failed to run analysis", http.StatusInternalServerError)
		return
	}
	s.jsonResponse(w, map[string]interface{}{
		"count":    len(report.ShadowAdmins),
		"accounts": report.ShadowAdmins,
	})
}

func (s *MockServer) handleOverPrivileged(w http.ResponseWriter, r *http.Request) {
	report, err := s.getOrRefreshAnalysis()
	if err != nil {
		s.errorResponse(w, "Failed to run analysis", http.StatusInternalServerError)
		return
	}
	s.jsonResponse(w, map[string]interface{}{
		"count":    len(report.OverPrivileged),
		"accounts": report.OverPrivileged,
	})
}

func (s *MockServer) handleHighRisk(w http.ResponseWriter, r *http.Request) {
	report, err := s.getOrRefreshAnalysis()
	if err != nil {
		s.errorResponse(w, "Failed to run analysis", http.StatusInternalServerError)
		return
	}
	s.jsonResponse(w, map[string]interface{}{
		"count":    len(report.HighRiskUsers),
		"accounts": report.HighRiskUsers,
	})
}

func (s *MockServer) handleAllUsers(w http.ResponseWriter, r *http.Request) {
	report, err := s.getOrRefreshAnalysis()
	if err != nil {
		s.errorResponse(w, "Failed to run analysis", http.StatusInternalServerError)
		return
	}
	s.jsonResponse(w, map[string]interface{}{
		"count": len(report.AllUserProfiles),
		"users": report.AllUserProfiles,
	})
}

func (s *MockServer) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(DashboardHTML))
}
