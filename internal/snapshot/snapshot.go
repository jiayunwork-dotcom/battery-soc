package snapshot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"battery-soc/internal/coulomb"
	"battery-soc/internal/kalman"
	"battery-soc/internal/ocv"
)

const CurrentVersion = 1

type Sample struct {
	DT      float64 `json:"dt"`
	Current float64 `json:"current"`
}

type Record struct {
	Version    int       `json:"version"`
	CapacityAh float64   `json:"capacity_ah"`
	InitSOC    float64   `json:"init_soc"`
	Chemistry  string    `json:"chemistry,omitempty"`
	Samples    []Sample  `json:"samples"`
	Voltages   []float64 `json:"voltages,omitempty"`
	CoulombSOC float64   `json:"coulomb_soc"`
	EKFSOC     float64   `json:"ekf_soc"`
	EKFP       float64   `json:"ekf_p"`
	OCVSOC     []float64 `json:"ocv_soc,omitempty"`
	OCVVoltage []float64 `json:"ocv_voltage,omitempty"`
}

func chemistryTable(name string) *ocv.Table {
	switch name {
	case "lifepo4":
		return ocv.DefaultLiFePO4()
	case "nmc", "":
		return ocv.DefaultNMC()
	default:
		return nil
	}
}

func Capture(capacityAh, initSOC float64, samples []coulomb.CurrentSample, voltages []float64, chemistry string) (Record, error) {
	if capacityAh <= 0 || math.IsNaN(capacityAh) || math.IsInf(capacityAh, 0) {
		return Record{}, fmt.Errorf("snapshot: capacity must be positive")
	}
	if initSOC < 0 || initSOC > 100 {
		return Record{}, fmt.Errorf("snapshot: init SOC out of range")
	}
	tbl := chemistryTable(chemistry)
	if chemistry != "" && tbl == nil {
		return Record{}, fmt.Errorf("snapshot: unknown chemistry %q", chemistry)
	}
	if tbl == nil {
		tbl = ocv.DefaultNMC()
	}
	if err := tbl.Validate(); err != nil {
		return Record{}, err
	}
	coulombSOC := coulomb.CoulombFromLogInit(capacityAh, initSOC, samples)
	ekf := kalman.NewEKF(initSOC)
	for i, s := range samples {
		if i < len(voltages) {
			ekf.StepWithVoltage(tbl, voltages[i], s.Current, s.DT, capacityAh)
		} else {
			z := ekf.PredictSOC(s.Current, s.DT, capacityAh)
			ekf.Step(z, s.Current, s.DT, capacityAh)
		}
	}
	stored := make([]Sample, len(samples))
	for i, s := range samples {
		stored[i] = Sample{DT: s.DT, Current: s.Current}
	}
	volts := append([]float64(nil), voltages...)
	rec := Record{
		Version:    CurrentVersion,
		CapacityAh: capacityAh,
		InitSOC:    initSOC,
		Chemistry:  chemistry,
		Samples:    stored,
		Voltages:   volts,
		CoulombSOC: coulombSOC,
		EKFSOC:     ekf.SOC,
		EKFP:       ekf.P,
		OCVSOC:     append([]float64(nil), tbl.SOC...),
		OCVVoltage: append([]float64(nil), tbl.Voltage...),
	}
	return rec, nil
}

func (r Record) SamplesAsCoulomb() []coulomb.CurrentSample {
	out := make([]coulomb.CurrentSample, len(r.Samples))
	for i, s := range r.Samples {
		out[i] = coulomb.CurrentSample{DT: s.DT, Current: s.Current}
	}
	return out
}

func (r Record) Table() (*ocv.Table, error) {
	if len(r.OCVSOC) >= 2 && len(r.OCVSOC) == len(r.OCVVoltage) {
		t := &ocv.Table{SOC: append([]float64(nil), r.OCVSOC...), Voltage: append([]float64(nil), r.OCVVoltage...)}
		if err := t.Validate(); err != nil {
			return nil, err
		}
		return t, nil
	}
	tbl := chemistryTable(r.Chemistry)
	if tbl == nil {
		return nil, fmt.Errorf("snapshot: no OCV table")
	}
	return tbl, nil
}

func (r Record) validate() error {
	if r.Version != CurrentVersion {
		return fmt.Errorf("snapshot: unsupported version %d", r.Version)
	}
	if r.CapacityAh <= 0 || math.IsNaN(r.CapacityAh) || math.IsInf(r.CapacityAh, 0) {
		return fmt.Errorf("snapshot: capacity must be positive")
	}
	if r.InitSOC < 0 || r.InitSOC > 100 {
		return fmt.Errorf("snapshot: init SOC out of range")
	}
	if r.Samples == nil {
		return fmt.Errorf("snapshot: missing samples")
	}
	return nil
}

func WriteFile(path string, rec Record) error {
	if rec.Version == 0 {
		rec.Version = CurrentVersion
	}
	if err := rec.validate(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		return fmt.Errorf("snapshot: empty marshal")
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func ReadFile(path string) (Record, error) {
	var rec Record
	raw, err := os.ReadFile(path)
	if err != nil {
		return rec, err
	}
	if len(raw) == 0 {
		return rec, fmt.Errorf("snapshot: empty file")
	}
	if !json.Valid(raw) {
		return rec, fmt.Errorf("snapshot: truncated or invalid JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rec); err != nil {
		return Record{}, fmt.Errorf("snapshot: %w", err)
	}
	if dec.More() {
		return Record{}, fmt.Errorf("snapshot: trailing content")
	}
	if err := rec.validate(); err != nil {
		return Record{}, err
	}
	return rec, nil
}

func (r Record) Matches(other Record) bool {
	if r.Version != other.Version {
		return false
	}
	if math.Abs(r.CapacityAh-other.CapacityAh) > 1e-9 {
		return false
	}
	if math.Abs(r.InitSOC-other.InitSOC) > 1e-9 {
		return false
	}
	if r.Chemistry != other.Chemistry {
		return false
	}
	if len(r.Samples) != len(other.Samples) {
		return false
	}
	for i := range r.Samples {
		if math.Abs(r.Samples[i].DT-other.Samples[i].DT) > 1e-12 {
			return false
		}
		if math.Abs(r.Samples[i].Current-other.Samples[i].Current) > 1e-9 {
			return false
		}
	}
	if math.Abs(r.CoulombSOC-other.CoulombSOC) > 1e-9 {
		return false
	}
	if math.Abs(r.EKFSOC-other.EKFSOC) > 1e-9 {
		return false
	}
	return true
}

func (r Record) ReplayAgrees() error {
	if err := r.validate(); err != nil {
		return err
	}
	live, err := Capture(r.CapacityAh, r.InitSOC, r.SamplesAsCoulomb(), r.Voltages, r.Chemistry)
	if err != nil {
		return err
	}
	if math.Abs(live.CoulombSOC-r.CoulombSOC) > 1e-9 {
		return fmt.Errorf("snapshot: coulomb SOC live %v stored %v", live.CoulombSOC, r.CoulombSOC)
	}
	if math.Abs(live.EKFSOC-r.EKFSOC) > 1e-9 {
		return fmt.Errorf("snapshot: EKF SOC live %v stored %v", live.EKFSOC, r.EKFSOC)
	}
	tbl, err := r.Table()
	if err != nil {
		return err
	}
	ekf := kalman.NewEKF(r.InitSOC)
	samples := r.SamplesAsCoulomb()
	for i, s := range samples {
		if i < len(r.Voltages) {
			ekf.StepWithVoltage(tbl, r.Voltages[i], s.Current, s.DT, r.CapacityAh)
		} else {
			z := ekf.PredictSOC(s.Current, s.DT, r.CapacityAh)
			ekf.Step(z, s.Current, s.DT, r.CapacityAh)
		}
	}
	if math.Abs(ekf.SOC-r.EKFSOC) > 1e-9 {
		return fmt.Errorf("snapshot: restored EKF SOC %v stored %v", ekf.SOC, r.EKFSOC)
	}
	return nil
}

func (r Record) ResumeEKF() (*kalman.EKF, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}
	if err := r.ReplayAgrees(); err != nil {
		return nil, err
	}
	return &kalman.EKF{SOC: r.EKFSOC, P: r.EKFP}, nil
}
