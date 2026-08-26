package thermal

import "math"

type Params struct {
	NominalTemp         float64
	TempCoeffCapacity   float64
	TempCoeffResistance float64
	MinTemp             float64
	MaxTemp             float64
}

func DefaultParams() Params {
	return Params{
		NominalTemp:         25.0,
		TempCoeffCapacity:   0.005,
		TempCoeffResistance: 0.015,
		MinTemp:             -20.0,
		MaxTemp:             60.0,
	}
}

func (p *Params) CapacityFactor(tempC float64) float64 {
	if tempC <= p.MinTemp {
		return 0
	}
	if tempC >= p.NominalTemp {
		return 1.0
	}
	delta := p.NominalTemp - tempC
	factor := 1.0 - p.TempCoeffCapacity*delta
	if factor < 0 {
		return 0
	}
	return factor
}

func (p *Params) EffectiveCapacity(nominalAh, tempC float64) float64 {
	return nominalAh * p.CapacityFactor(tempC)
}

func (p *Params) ResistanceFactor(tempC float64) float64 {
	if tempC >= p.NominalTemp {
		return 1.0
	}
	delta := p.NominalTemp - tempC
	return 1.0 + p.TempCoeffResistance*delta
}

func (p *Params) VoltageDropCorrection(current, rNominal, tempC float64) float64 {
	factor := p.ResistanceFactor(tempC)
	return math.Abs(current) * rNominal * (factor - 1)
}

func (p *Params) InRange(tempC float64) bool {
	return tempC >= p.MinTemp && tempC <= p.MaxTemp
}

func (p *Params) HeatGeneration(current, rNominal, tempC float64) float64 {
	factor := p.ResistanceFactor(tempC)
	return current * current * rNominal * factor
}

func ThermalRunaway(tempC, criticalTemp float64) bool {
	return tempC >= criticalTemp
}

func CoolingRate(cellTemp, ambientTemp, thermalConstant float64) float64 {
	return -thermalConstant * (cellTemp - ambientTemp)
}
