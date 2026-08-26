package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health code %d", rec.Code)
	}
	if rec.Body.String() != "{\"status\":\"ok\"}" && !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("health body %q", rec.Body.String())
	}
}

func TestSOCEndpoint(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"capacity_ah":50,"init_soc":50,"samples":[{"dt":1,"current":5},{"dt":1,"current":-5}]}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/soc", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("soc code %d body %s", rec.Code, rec.Body.String())
	}
	var resp socResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Steps != 2 {
		t.Fatalf("steps %d", resp.Steps)
	}
	if resp.SOC != 50 {
		t.Fatalf("symmetric charge/discharge SOC %v want 50", resp.SOC)
	}
	if resp.SOCEfficiency >= resp.SOC {
		t.Fatalf("efficiency round-trip should drop SOC: eff=%v raw=%v", resp.SOCEfficiency, resp.SOC)
	}
}

func TestSOCInvalidCapacity(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"capacity_ah":0,"samples":[{"dt":1,"current":5}]}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/soc", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body %s", rec.Code, rec.Body.String())
	}
}

func TestSOCEmptySamples(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"capacity_ah":50,"samples":[]}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/soc", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body %s", rec.Code, rec.Body.String())
	}
}

func TestSOCEmptyBody(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/soc", bytes.NewReader(nil))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestSOCMethodNotAllowed(t *testing.T) {
	srv := New(DefaultConfig())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/soc", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

func TestEKFEndpoint(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"capacity_ah":50,"init_soc":50,"chemistry":"nmc","samples":[{"dt":1,"current":0}],"voltages":[3.73]}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/ekf", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("ekf code %d body %s", rec.Code, rec.Body.String())
	}
	var resp ekfResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.SOC <= 0 || resp.SOC > 100 {
		t.Fatalf("soc %v", resp.SOC)
	}
	if len(resp.Trace) != 1 {
		t.Fatalf("trace %d", len(resp.Trace))
	}
}

func TestEKFVoltageLength(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"capacity_ah":50,"samples":[{"dt":1,"current":0},{"dt":1,"current":0}],"voltages":[3.73]}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/ekf", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body %s", rec.Code, rec.Body.String())
	}
}

func TestEKFUnknownChemistry(t *testing.T) {
	srv := New(DefaultConfig())
	raw := []byte(`{"capacity_ah":50,"chemistry":"lead-acid","samples":[{"dt":1,"current":0}]}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/ekf", bytes.NewReader(raw))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body %s", rec.Code, rec.Body.String())
	}
}
