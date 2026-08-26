package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"battery-soc/internal/coulomb"
	"battery-soc/internal/kalman"
	"battery-soc/internal/ocv"
)

type Server struct {
	mux  *http.ServeMux
	addr string
}

type Config struct {
	Addr string
}

type sampleJSON struct {
	DT      float64 `json:"dt"`
	Current float64 `json:"current"`
}

type socRequest struct {
	CapacityAh float64      `json:"capacity_ah"`
	InitSOC    float64      `json:"init_soc"`
	Samples    []sampleJSON `json:"samples"`
}

type socResponse struct {
	SOC           float64 `json:"soc"`
	SOCEfficiency float64 `json:"soc_with_efficiency"`
	RoundTripEff  float64 `json:"round_trip_eff"`
	ThroughputAh  float64 `json:"throughput_ah"`
	NetAh         float64 `json:"net_ah"`
	Steps         int     `json:"steps"`
}

type ekfRequest struct {
	CapacityAh float64      `json:"capacity_ah"`
	InitSOC    float64      `json:"init_soc"`
	Chemistry  string       `json:"chemistry"`
	Samples    []sampleJSON `json:"samples"`
	Voltages   []float64    `json:"voltages"`
}

type ekfResponse struct {
	SOC        float64   `json:"soc"`
	P          float64   `json:"p"`
	CoulombSOC float64   `json:"coulomb_soc"`
	Trace      []float64 `json:"trace"`
}

func DefaultConfig() Config {
	return Config{Addr: ":8080"}
}

func New(cfg Config) *Server {
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	s := &Server{mux: http.NewServeMux(), addr: cfg.Addr}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) Addr() string { return s.addr }

func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/soc", s.handleSOC)
	s.mux.HandleFunc("/api/ekf", s.handleEKF)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

var decodeLive []coulomb.CurrentSample

func decodeSamples(in []sampleJSON) ([]coulomb.CurrentSample, error) {
	if len(in) == 0 {
		return nil, fmt.Errorf("samples required")
	}
	if cap(decodeLive) < len(in) {
		decodeLive = make([]coulomb.CurrentSample, 0, len(in)+4)
	} else {
		decodeLive = decodeLive[:0]
	}
	for i, s := range in {
		if s.DT <= 0 {
			return nil, fmt.Errorf("sample %d: dt must be positive", i)
		}
		decodeLive = append(decodeLive, coulomb.CurrentSample{DT: s.DT, Current: s.Current})
	}
	return decodeLive, nil
}

func (s *Server) handleSOC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req socRequest
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.CapacityAh <= 0 {
		httpError(w, http.StatusUnprocessableEntity, "capacity_ah must be positive")
		return
	}
	initSOC := req.InitSOC
	if initSOC == 0 {
		initSOC = 50
	}
	if initSOC < 0 || initSOC > 100 {
		httpError(w, http.StatusUnprocessableEntity, "init_soc out of range")
		return
	}
	samples, err := decodeSamples(req.Samples)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	eff := coulomb.DefaultEfficiency()
	writeJSON(w, socResponse{
		SOC:           coulomb.CoulombFromLogInit(req.CapacityAh, initSOC, samples),
		SOCEfficiency: coulomb.CoulombFromLogWithEfficiencyInit(req.CapacityAh, initSOC, samples, eff),
		RoundTripEff:  coulomb.RoundTripEfficiency(eff),
		ThroughputAh:  coulomb.AhThroughput(samples),
		NetAh:         coulomb.NetAh(samples),
		Steps:         len(samples),
	})
}

func lookupTable(chemistry string) (*ocv.Table, error) {
	switch chemistry {
	case "", "nmc":
		return ocv.DefaultNMC(), nil
	case "lifepo4":
		return ocv.DefaultLiFePO4(), nil
	default:
		return nil, fmt.Errorf("unknown chemistry %q", chemistry)
	}
}

func (s *Server) handleEKF(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req ekfRequest
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.CapacityAh <= 0 {
		httpError(w, http.StatusUnprocessableEntity, "capacity_ah must be positive")
		return
	}
	initSOC := req.InitSOC
	if initSOC == 0 {
		initSOC = 50
	}
	if initSOC < 0 || initSOC > 100 {
		httpError(w, http.StatusUnprocessableEntity, "init_soc out of range")
		return
	}
	samples, err := decodeSamples(req.Samples)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if len(req.Voltages) > 0 && len(req.Voltages) != len(samples) {
		httpError(w, http.StatusUnprocessableEntity, "voltages length must match samples")
		return
	}
	tbl, err := lookupTable(req.Chemistry)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	ekf := kalman.NewEKF(initSOC)
	trace := make([]float64, len(samples))
	for i, s := range samples {
		if i < len(req.Voltages) {
			trace[i] = ekf.StepWithVoltage(tbl, req.Voltages[i], s.Current, s.DT, req.CapacityAh)
		} else {
			z := ekf.PredictSOC(s.Current, s.DT, req.CapacityAh)
			trace[i] = ekf.Step(z, s.Current, s.DT, req.CapacityAh)
		}
	}
	writeJSON(w, ekfResponse{
		SOC:        ekf.SOC,
		P:          ekf.P,
		CoulombSOC: coulomb.CoulombFromLogInit(req.CapacityAh, initSOC, samples),
		Trace:      trace,
	})
}

func readJSON(r *http.Request, v interface{}) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 10*1024*1024))
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}
	if len(body) == 0 {
		return fmt.Errorf("empty request body")
	}
	return json.Unmarshal(body, v)
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
