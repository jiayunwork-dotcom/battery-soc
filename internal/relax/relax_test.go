package relax

import (
	"math"
	"testing"

	"battery-soc/internal/coulomb"
	"battery-soc/internal/ocv"
)

func TestRestDoesNotChangeSOC(t *testing.T) {
	tbl := ocv.DefaultNMC()
	c, err := NewCellRC(60, 50, tbl, DefaultNMC())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Step(-10, 0.2); err != nil {
		t.Fatal(err)
	}
	socAfterPulse := c.SOC
	vRest, err := c.Rest(0.5)
	if err != nil {
		t.Fatal(err)
	}
	if c.SOC != socAfterPulse {
		t.Fatalf("rest changed SOC %v -> %v", socAfterPulse, c.SOC)
	}
	if vRest <= 0 {
		t.Fatalf("rest voltage %v", vRest)
	}
}

func TestVoltageRecoversTowardOCV(t *testing.T) {
	tbl := ocv.DefaultNMC()
	pol := Polarization{TauH: 0.1, ROhm: 0.02}
	c, err := NewCellRC(50, 50, tbl, pol)
	if err != nil {
		t.Fatal(err)
	}
	vPulse, err := c.Step(-20, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	ocvPulse := c.OCV()
	if vPulse >= ocvPulse {
		t.Fatalf("discharge pulse must pull terminal below OCV: v=%v ocv=%v", vPulse, ocvPulse)
	}
	vRest, err := c.Rest(1.0)
	if err != nil {
		t.Fatal(err)
	}
	gapPulse := ocvPulse - vPulse
	gapRest := c.OCV() - vRest
	if gapRest >= gapPulse {
		t.Fatalf("rest must shrink |V-OCV|: pulse=%v rest=%v", gapPulse, gapRest)
	}
	plain := coulomb.CoulombSOC(50, 50, -20, 0.05)
	plain = coulomb.CoulombSOC(50, plain, 0, 1.0)
	if math.Abs(c.SOC-plain) > 1e-9 {
		t.Fatalf("SOC after pulse+rest must equal Coulomb: %v vs %v", c.SOC, plain)
	}
}

func TestPulseThenRestOvershootDecays(t *testing.T) {
	got, err := RestVoltage(3.7, 3.9, 0.2, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	if got >= 3.9 || got <= 3.7 {
		t.Fatalf("partial rest should sit between OCV and terminal: %v", got)
	}
	late, err := RestVoltage(3.7, 3.9, 0.2, 5)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(late-3.7) > 1e-6 {
		t.Fatalf("long rest must reach OCV, got %v", late)
	}
}

func TestNewCellRCRejects(t *testing.T) {
	if _, err := NewCellRC(50, 0, ocv.DefaultNMC(), DefaultNMC()); err == nil {
		t.Fatal("zero capacity must fail")
	}
	if _, err := NewCellRC(50, 50, nil, DefaultNMC()); err == nil {
		t.Fatal("nil table must fail")
	}
}
