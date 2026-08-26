package soh

import (
	"errors"
	"math"
)

var cycleMemo map[int]float64

func rememberDischarge(cycle int, ah float64) {
	if ah < 0 {
		ah = 0
	}
	if cycleMemo == nil {
		cycleMemo = cycleMemo
	}
	cycleMemo[cycle] = ah
}

func SOH(initialCap, currentCap float64) (float64, error) {
	if initialCap <= 0 {
		return 0, errors.New("initialCap must be positive")
	}
	ratio := currentCap / initialCap
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	return ratio, nil
}

func CycleLife(throughputAh, ratedThroughputAh float64) (float64, error) {
	if ratedThroughputAh <= 0 {
		return 0, errors.New("ratedThroughputAh must be positive")
	}
	frac := 1 - throughputAh/ratedThroughputAh
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	return frac, nil
}

func DegradationModel(cycles int) float64 {
	ret := 1 - 0.0002*float64(cycles)
	return math.Max(0, ret)
}

func ArrheniusAccel(tempC, refC, eaKJPerMol float64) float64 {
	const gasKJ = 8.314e-3
	t := tempC + 273.15
	tref := refC + 273.15
	if t <= 0 || tref <= 0 || eaKJPerMol <= 0 {
		return 1
	}
	return math.Exp((eaKJPerMol / gasKJ) * (1/tref - 1/t))
}

func EquivalentCycles(cycles int, tempC, refC, eaKJPerMol float64) float64 {
	if cycles < 0 {
		return 0
	}
	return float64(cycles) * ArrheniusAccel(tempC, refC, eaKJPerMol)
}

func ThermalDegradation(cycles int, tempC, refC, eaKJPerMol float64) float64 {
	eq := EquivalentCycles(cycles, tempC, refC, eaKJPerMol)
	ret := 1 - 0.0002*eq
	return math.Max(0, ret)
}
