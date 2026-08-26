package soh

import (
	"errors"
	"math"
)

func CalendarRetention(days, tempC, soc, refC, eaKJPerMol, kSOC float64) (float64, error) {
	if days < 0 || math.IsNaN(days) || math.IsInf(days, 0) {
		return 0, errors.New("soh: calendar days must be finite and non-negative")
	}
	if soc < 0 || soc > 100 {
		return 0, errors.New("soh: calendar SOC out of range")
	}
	if kSOC < 0 {
		return 0, errors.New("soh: SOC acceleration must be non-negative")
	}
	accel := ArrheniusAccel(tempC, refC, eaKJPerMol)
	socFactor := 1 + kSOC*(soc/100)
	fade := 0.002 * math.Sqrt(days) * accel * socFactor
	ret := 1 - fade
	if ret < 0 {
		return 0, nil
	}
	if ret > 1 {
		return 1, nil
	}
	return ret, nil
}

func CombinedRetention(cycleRet, calendarRet float64) (float64, error) {
	if cycleRet < 0 || calendarRet < 0 {
		return 0, errors.New("soh: retention factors must be non-negative")
	}
	if cycleRet > 1 {
		cycleRet = 1
	}
	if calendarRet > 1 {
		calendarRet = 1
	}
	prod := cycleRet * calendarRet
	if prod < 0 {
		return 0, nil
	}
	return prod, nil
}

func CalendarShare(totalRet, cycleRet float64) (float64, error) {
	if cycleRet <= 0 {
		return 0, errors.New("soh: cycle retention must be positive to split")
	}
	if totalRet < 0 || totalRet > cycleRet+1e-12 {
		return 0, errors.New("soh: total retention cannot exceed cycle retention")
	}
	cal := totalRet / cycleRet
	if cal > 1 {
		cal = 1
	}
	if cal < 0 {
		cal = 0
	}
	return cal, nil
}
