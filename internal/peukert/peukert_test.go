package peukert

import (
	"math"
	"testing"

	"battery-soc/internal/coulomb"
)

func TestPeukertAtRefEqualsNominal(t *testing.T) {
	p := DefaultLiIon()
	ceff, err := p.EffectiveCapacity(-p.RefCurrent)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(ceff-p.NominalAh) > 1e-9 {
		t.Fatalf("at I_ref capacity %v want %v", ceff, p.NominalAh)
	}
	soc, err := p.StepSOC(80, -p.RefCurrent, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	plain := coulomb.CoulombSOC(p.NominalAh, 80, -p.RefCurrent, 0.1)
	if math.Abs(soc-plain) > 1e-9 {
		t.Fatalf("Peukert at I_ref must match Coulomb: %v vs %v", soc, plain)
	}
}

func TestPeukertHigherRateReducesCapacity(t *testing.T) {
	p := DefaultLeadAcid()
	cRef, err := p.EffectiveCapacity(-p.RefCurrent)
	if err != nil {
		t.Fatal(err)
	}
	cFast, err := p.EffectiveCapacity(-2 * p.RefCurrent)
	if err != nil {
		t.Fatal(err)
	}
	if cFast >= cRef {
		t.Fatalf("2x I_ref must reduce available Ah: fast=%v ref=%v", cFast, cRef)
	}
	slowSOC, err := p.StepSOC(80, -p.RefCurrent, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	fastSOC, err := p.StepSOC(80, -2*p.RefCurrent, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	if fastSOC >= slowSOC {
		t.Fatalf("same Ah at higher C-rate must drop SOC more: fast=%v slow=%v", fastSOC, slowSOC)
	}
}

func TestPeukertChargeUsesNominal(t *testing.T) {
	p := DefaultLiIon()
	got, err := p.StepSOC(40, 25, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	want := coulomb.CoulombSOC(p.NominalAh, 40, 25, 0.2)
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("charge must ignore Peukert: %v vs %v", got, want)
	}
}

func TestPeukertLogVsCoulombAtRef(t *testing.T) {
	p := DefaultLiIon()
	samples := []coulomb.CurrentSample{
		{DT: 0.1, Current: -p.RefCurrent},
		{DT: 0.1, Current: p.RefCurrent},
		{DT: 0.2, Current: -2 * p.RefCurrent},
	}
	refOnly := []coulomb.CurrentSample{samples[0], samples[1]}
	pk, err := p.FromLog(50, refOnly)
	if err != nil {
		t.Fatal(err)
	}
	plain := coulomb.CoulombFromLogInit(p.NominalAh, 50, refOnly)
	if math.Abs(pk-plain) > 1e-9 {
		t.Fatalf("charge+I_ref discharge must match Coulomb: peukert=%v coulomb=%v", pk, plain)
	}
	mixed, err := p.FromLog(50, samples)
	if err != nil {
		t.Fatal(err)
	}
	plainAll := coulomb.CoulombFromLogInit(p.NominalAh, 50, samples)
	if mixed >= plainAll {
		t.Fatalf("high-rate tail must leave SOC below Coulomb: peukert=%v coulomb=%v", mixed, plainAll)
	}
}

func TestPeukertRejectsBadParams(t *testing.T) {
	bad := Params{NominalAh: 50, Exponent: 1.0, RefCurrent: 10}
	if _, err := bad.EffectiveCapacity(-10); err == nil {
		t.Fatal("k=1 must be rejected")
	}
	if _, err := DefaultLiIon().TimeToEmptyH(50, 5); err == nil {
		t.Fatal("charge current has no empty time")
	}
}
