package coulomb

type Efficiency struct {
	ChargeEff    float64
	DischargeEff float64
}

func DefaultEfficiency() Efficiency {
	return Efficiency{ChargeEff: 0.99, DischargeEff: 0.995}
}

func (e *Efficiency) AdjustedCurrent(current float64) float64 {
	if current > 0 {
		return current * e.ChargeEff
	}
	if current < 0 {
		return current / e.DischargeEff
	}
	return 0
}

func CoulombSOCWithEfficiency(capacityAh, prevSOC, current, dtH float64, eff Efficiency) float64 {
	adjCurrent := eff.AdjustedCurrent(current)
	return CoulombSOC(capacityAh, prevSOC, adjCurrent, dtH)
}

func CoulombFromLogWithEfficiencyInit(capacityAh, initSOC float64, samples []CurrentSample, eff Efficiency) float64 {
	soc := clampSOC(initSOC)
	for _, s := range samples {
		soc = CoulombSOCWithEfficiency(capacityAh, soc, s.Current, s.DT, eff)
	}
	return soc
}

func CoulombFromLogWithEfficiency(capacityAh float64, samples []CurrentSample, eff Efficiency) float64 {
	return CoulombFromLogWithEfficiencyInit(capacityAh, 50.0, samples, eff)
}

func RoundTripEfficiency(eff Efficiency) float64 {
	return eff.ChargeEff * eff.DischargeEff
}

func EnergyLoss(chargeAh, nominalV float64, eff Efficiency) float64 {
	energyIn := chargeAh * nominalV
	energyOut := energyIn * RoundTripEfficiency(eff)
	return energyIn - energyOut
}
