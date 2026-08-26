package cell

import (
	"testing"

	"battery-soc/internal/coulomb"
	"battery-soc/internal/peukert"
	"battery-soc/internal/profile"
	"battery-soc/internal/thermal"
)

func TestNewCellDefaults(t *testing.T) {
	c, err := New(DefaultConfig())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	st := c.State()
	if st.SOC != 50 {
		t.Errorf("SOC = %f, want 50", st.SOC)
	}
	if st.Voltage < 3.5 || st.Voltage > 4.0 {
		t.Errorf("Voltage = %f, expected 3.5-4.0", st.Voltage)
	}
}

func TestCellCharge(t *testing.T) {
	c, _ := New(DefaultConfig())
	c.Step(10, 1.0)
	st := c.State()
	if st.SOC <= 50 {
		t.Errorf("SOC should increase on charge, got %f", st.SOC)
	}
}

func TestPackMinSOC(t *testing.T) {
	p, err := NewPack(3, DefaultConfig())
	if err != nil {
		t.Fatalf("NewPack: %v", err)
	}
	p.Step(-10, 1.0)
	if p.MinSOC() >= 50 {
		t.Errorf("MinSOC should decrease on discharge, got %f", p.MinSOC())
	}
}

func TestPackRunProfile(t *testing.T) {
	p, _ := NewPack(2, DefaultConfig())
	samples := []coulomb.CurrentSample{
		{DT: 0.5, Current: 5},
		{DT: 0.5, Current: -5},
	}
	voltages := p.RunProfile(samples)
	if len(voltages) != 2 {
		t.Fatalf("got %d voltages, want 2", len(voltages))
	}
}

func TestPackSOCAfterBalance(t *testing.T) {
	p, err := NewPack(3, DefaultConfig())
	if err != nil {
		t.Fatalf("NewPack: %v", err)
	}
	p.Cells[0].Step(20, 1.0)
	before := p.Imbalance()
	if before < 10 {
		t.Fatalf("expected a large imbalance after skewing one cell, got %v", before)
	}
	cfg := DefaultBalanceConfig()
	cfg.BalanceCurr = 10
	cfg.BalanceTime = 0.5
	n := BalanceUntilConverged(p, cfg, 40)
	if n == 0 {
		t.Fatal("expected balancing steps")
	}
	after := p.Imbalance()
	if after >= before {
		t.Fatalf("imbalance did not shrink: %v -> %v", before, after)
	}
}

func TestCellStepCoupledHeatRaisesCapacity(t *testing.T) {
	cfg := DefaultConfig()
	cfg.InitialTemp = 0
	cold, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	coupled, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	sim := thermal.NewSimulation(0, 0, 80, 0.2)
	samples := profile.CC(-10, 0.05, 20)
	cold.RunProfile(samples)
	coupled.RunProfileCoupled(sim, samples)
	if coupled.State().Temperature <= cold.State().Temperature {
		t.Fatalf("coupled cell should heat, T=%v isothermal=%v", coupled.State().Temperature, cold.State().Temperature)
	}
	if coupled.State().SOC <= cold.State().SOC {
		t.Fatalf("warmer cell should retain more SOC on the same discharge Ah, coupled=%v cold=%v", coupled.State().SOC, cold.State().SOC)
	}
}

func TestCellStepPeukertHighRateDropsMore(t *testing.T) {
	cfg := DefaultConfig()
	cfg.NominalCapacity = 50
	plain, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	rated, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := peukert.Params{NominalAh: 50, Exponent: 1.15, RefCurrent: 5}
	plain.Step(-10, 0.2)
	if err := rated.StepPeukert(p, -10, 0.2); err != nil {
		t.Fatal(err)
	}
	if rated.State().SOC >= plain.State().SOC {
		t.Fatalf("Peukert at 2x I_ref must drop SOC more: peukert=%v coulomb=%v", rated.State().SOC, plain.State().SOC)
	}
}
