package kalman

import (
	"testing"

	"battery-soc/internal/ocv"
)

func TestNewEKF_Init(t *testing.T) {
	k := NewEKF(42)
	if k == nil {
		t.Fatal("NewEKF returned nil")
	}
	if k.SOC != 42 {
		t.Fatalf("expected SOC 42, got %v", k.SOC)
	}
	if k.P <= 0 {
		t.Fatalf("expected positive P, got %v", k.P)
	}
}

func TestEKFStep_Correction(t *testing.T) {
	k := NewEKF(50)
	got := k.Step(70, 0, 1, 50)
	if got <= 50 || got >= 70 {
		t.Fatalf("expected correction strictly between 50 and 70, got %v", got)
	}
	if k.SOC != got {
		t.Fatalf("k.SOC not updated: %v != %v", k.SOC, got)
	}
	k2 := NewEKF(10)
	if out := k2.Step(-1000, 0, 1, 50); out != 0 {
		t.Fatalf("expected clamp to 0, got %v", out)
	}
}

func TestStepWithVoltage(t *testing.T) {
	tbl := ocv.DefaultNMC()
	k := NewEKF(20)
	v50 := tbl.VoltageAtSOC(50)
	got := k.StepWithVoltage(tbl, v50, 0, 1, 50)
	if got <= 20 || got >= 50 {
		t.Fatalf("OCV measurement at 50%% should pull SOC from 20 toward 50, got %v", got)
	}
}

func TestForwardBackward(t *testing.T) {
	n := 8
	meas := make([]float64, n)
	curr := make([]float64, n)
	for i := 0; i < n; i++ {
		meas[i] = 40 + float64(i)*2
		curr[i] = 0
	}
	filt, sm := ForwardBackward(meas, curr, 0.1, 50, DefaultTuning())
	if len(filt) != n || len(sm) != n {
		t.Fatalf("len filt=%d sm=%d", len(filt), len(sm))
	}
	if sm[n-1] != filt[n-1] {
		t.Fatalf("smoother terminal %v must equal filter terminal %v", sm[n-1], filt[n-1])
	}
}
