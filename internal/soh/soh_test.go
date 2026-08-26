package soh

import (
	"math"
	"testing"
)

func TestSOH_Error(t *testing.T) {
	if _, err := SOH(0, 40); err == nil {
		t.Fatal("expected error for initialCap=0")
	}
	if _, err := SOH(-5, 40); err == nil {
		t.Fatal("expected error for negative initialCap")
	}
}

func TestSOH_Ratio(t *testing.T) {
	got, err := SOH(100, 80)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(got-0.8) > 1e-9 {
		t.Fatalf("expected 0.8, got %v", got)
	}
	if c, _ := SOH(100, 120); c != 1 {
		t.Fatalf("expected clamp to 1, got %v", c)
	}
}

func TestCycleLife_Error(t *testing.T) {
	if _, err := CycleLife(10, 0); err == nil {
		t.Fatal("expected error for ratedThroughputAh=0")
	}
	if _, err := CycleLife(10, -1); err == nil {
		t.Fatal("expected error for negative ratedThroughputAh")
	}
}

func TestDegradationModel_Retention(t *testing.T) {
	if DegradationModel(0) != 1 {
		t.Fatal("expected 1.0 at 0 cycles")
	}
	if math.Abs(DegradationModel(1000)-0.8) > 1e-9 {
		t.Fatalf("expected 0.8 at 1000 cycles, got %v", DegradationModel(1000))
	}
	if DegradationModel(100000) != 0 {
		t.Fatal("expected 0 floor at very high cycles")
	}
}

func TestCycleHistoryPredictEOL(t *testing.T) {
	h := NewCycleHistory(100)
	for i := 1; i <= 10; i++ {
		h.Add(CycleRecord{
			CycleNumber:    i,
			DischargeCapAh: 100 - float64(i),
			ChargeCapAh:    102,
		})
	}
	eol := h.PredictEOL(0.8)
	if eol <= 0 {
		t.Fatalf("expected positive EOL cycles, got %d", eol)
	}
	if h.LatestSOH() >= 1 {
		t.Fatalf("latest SOH should drop, got %v", h.LatestSOH())
	}
}

func TestThermalDegradationAccelerates(t *testing.T) {
	cold := ThermalDegradation(500, 25, 25, 30)
	hot := ThermalDegradation(500, 45, 25, 30)
	if hot >= cold {
		t.Fatalf("45C should age faster than 25C: hot=%v cold=%v", hot, cold)
	}
	if ArrheniusAccel(45, 25, 30) <= 1 {
		t.Fatal("hot Arrhenius factor must exceed 1")
	}
}

func TestCalendarHotFasterThanCold(t *testing.T) {
	cold, err := CalendarRetention(365, 25, 50, 25, 30, 0.3)
	if err != nil {
		t.Fatal(err)
	}
	hot, err := CalendarRetention(365, 45, 50, 25, 30, 0.3)
	if err != nil {
		t.Fatal(err)
	}
	if hot >= cold {
		t.Fatalf("calendar fade must accelerate at 45C: hot=%v cold=%v", hot, cold)
	}
	highSOC, err := CalendarRetention(365, 25, 90, 25, 30, 0.3)
	if err != nil {
		t.Fatal(err)
	}
	if highSOC >= cold {
		t.Fatalf("high SOC must age faster: high=%v mid=%v", highSOC, cold)
	}
	cyc := DegradationModel(500)
	comb, err := CombinedRetention(cyc, cold)
	if err != nil {
		t.Fatal(err)
	}
	if comb >= cyc || comb >= cold {
		t.Fatalf("combined must be below both factors: %v cycle=%v cal=%v", comb, cyc, cold)
	}
}
