package coulomb

import "testing"

func TestCoulombSOC_ChargeDischarge(t *testing.T) {
	if got := CoulombSOC(50, 50, 5, 1); got != 60 {
		t.Fatalf("expected 60, got %v", got)
	}
	if got := CoulombSOC(50, 50, -50, 1); got != 0 {
		t.Fatalf("expected 0, got %v", got)
	}
	if got := CoulombSOC(50, 95, 50, 1); got != 100 {
		t.Fatalf("expected 100, got %v", got)
	}
}

func TestCoulombFromLogWithEfficiency(t *testing.T) {
	samples := []CurrentSample{{DT: 1, Current: 10}, {DT: 1, Current: -10}}
	raw := CoulombFromLog(50, samples)
	eff := DefaultEfficiency()
	adj := CoulombFromLogWithEfficiency(50, samples, eff)
	if adj >= raw {
		t.Fatalf("efficiency round-trip should leave lower SOC: adj=%v raw=%v", adj, raw)
	}
	rt := RoundTripEfficiency(eff)
	if rt >= 1 || rt <= 0 {
		t.Fatalf("round trip %v", rt)
	}
}

func TestTraceFromLog(t *testing.T) {
	samples := []CurrentSample{{DT: 1, Current: 5}, {DT: 1, Current: -5}}
	tr := TraceFromLog(50, 50, samples)
	if len(tr) != 3 {
		t.Fatalf("len %d want 3", len(tr))
	}
	if tr[0] != 50 || tr[2] != 50 {
		t.Fatalf("round trip %v", tr)
	}
	if CoulombFromLogInit(50, 50, samples) != tr[len(tr)-1] {
		t.Fatal("trace terminal must match CoulombFromLogInit")
	}
	if AhThroughput(samples) != 10 {
		t.Fatalf("throughput %v want 10", AhThroughput(samples))
	}
	if NetAh(samples) != 0 {
		t.Fatalf("net Ah %v want 0", NetAh(samples))
	}
}

func TestCoulombFromLog_Slice(t *testing.T) {
	samples := []CurrentSample{
		{DT: 1, Current: 5},
		{DT: 1, Current: -5},
		{DT: 1, Current: -50},
	}
	if got := CoulombFromLog(50, samples); got != 0 {
		t.Fatalf("expected 0, got %v", got)
	}
	if empty := CoulombFromLog(50, nil); empty != 50 {
		t.Fatalf("expected 50 for empty slice, got %v", empty)
	}
}
