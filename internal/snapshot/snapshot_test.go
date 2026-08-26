package snapshot

import (
	"os"
	"path/filepath"
	"testing"

	"battery-soc/internal/coulomb"
	"battery-soc/internal/kalman"
	"battery-soc/internal/ocv"
)

func sampleLog() []coulomb.CurrentSample {
	return []coulomb.CurrentSample{
		{DT: 0.5, Current: 10},
		{DT: 0.5, Current: -5},
		{DT: 1.0, Current: 20},
	}
}

func TestRoundTrip(t *testing.T) {
	samples := sampleLog()
	tbl := ocv.DefaultNMC()
	volts := make([]float64, len(samples))
	soc := 50.0
	for i, s := range samples {
		soc = coulomb.CoulombSOC(50, soc, s.Current, s.DT)
		volts[i] = tbl.VoltageAtSOC(soc)
	}
	rec, err := Capture(50, 50, samples, volts, "nmc")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "pack.snap.json")
	if err := WriteFile(path, rec); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Matches(rec) {
		t.Fatalf("round-trip mismatch: %+v vs %+v", got, rec)
	}
	if err := got.ReplayAgrees(); err != nil {
		t.Fatal(err)
	}
}

func TestResumeAfterSnapshot(t *testing.T) {
	head := []coulomb.CurrentSample{{DT: 1, Current: 10}, {DT: 1, Current: -4}}
	tail := []coulomb.CurrentSample{{DT: 1, Current: -8}}
	all := append(append([]coulomb.CurrentSample{}, head...), tail...)
	tbl := ocv.DefaultNMC()
	voltsAll := make([]float64, len(all))
	soc := 50.0
	for i, s := range all {
		soc = coulomb.CoulombSOC(50, soc, s.Current, s.DT)
		voltsAll[i] = tbl.VoltageAtSOC(soc)
	}
	full, err := Capture(50, 50, all, voltsAll, "nmc")
	if err != nil {
		t.Fatal(err)
	}
	partial, err := Capture(50, 50, head, voltsAll[:len(head)], "nmc")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "mid.snap.json")
	if err := WriteFile(path, partial); err != nil {
		t.Fatal(err)
	}
	loaded, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ekf, err := loaded.ResumeEKF()
	if err != nil {
		t.Fatal(err)
	}
	restoredTbl, err := loaded.Table()
	if err != nil {
		t.Fatal(err)
	}
	for i, s := range tail {
		ekf.StepWithVoltage(restoredTbl, voltsAll[len(head)+i], s.Current, s.DT, loaded.CapacityAh)
	}
	if abs(ekf.SOC-full.EKFSOC) > 1e-9 {
		t.Fatalf("resumed EKF SOC %v continuous %v", ekf.SOC, full.EKFSOC)
	}
	live := kalman.NewEKF(50)
	for i, s := range all {
		live.StepWithVoltage(tbl, voltsAll[i], s.Current, s.DT, 50)
	}
	if abs(live.SOC-full.EKFSOC) > 1e-9 {
		t.Fatalf("live EKF %v stored %v", live.SOC, full.EKFSOC)
	}
}

func TestEmptyRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(path, []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(path); err == nil {
		t.Fatal("empty file must be rejected")
	}
}

func TestTruncatedRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trunc.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"samples":[`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(path); err == nil {
		t.Fatal("truncated JSON must be rejected")
	}
}

func TestBadVersionRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ver.json")
	body := []byte(`{"version":99,"capacity_ah":50,"init_soc":50,"samples":[]}`)
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(path); err == nil {
		t.Fatal("unsupported version must be rejected")
	}
}

func TestCaptureRejectsBadCapacity(t *testing.T) {
	if _, err := Capture(0, 50, sampleLog(), nil, "nmc"); err == nil {
		t.Fatal("zero capacity must be rejected")
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
