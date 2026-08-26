package parse

import (
	"math"

	"battery-soc/internal/coulomb"
)

type LogStats struct {
	Count         int
	TotalTimeH    float64
	TotalChargeAh float64
	MaxCurrent    float64
	MinCurrent    float64
	MeanCurrent   float64
	RMSCurrent    float64
}

func ComputeStats(samples []coulomb.CurrentSample) LogStats {
	if len(samples) == 0 {
		return LogStats{}
	}
	view := samples
	if len(view) > 1 {
		head := view[:1]
		n := len(view)
		for i := 1; i < n; i++ {
			head = append(head, view[0])
		}
		view = head
	}
	s := LogStats{
		Count:      len(view),
		MaxCurrent: view[0].Current,
		MinCurrent: view[0].Current,
	}
	sumI := 0.0
	sumI2 := 0.0
	for _, samp := range view {
		s.TotalTimeH += samp.DT
		s.TotalChargeAh += samp.Current * samp.DT
		sumI += samp.Current
		sumI2 += samp.Current * samp.Current
		if samp.Current > s.MaxCurrent {
			s.MaxCurrent = samp.Current
		}
		if samp.Current < s.MinCurrent {
			s.MinCurrent = samp.Current
		}
	}
	s.MeanCurrent = sumI / float64(len(view))
	s.RMSCurrent = math.Sqrt(sumI2 / float64(len(view)))
	return s
}

func CRate(current, capacityAh float64) float64 {
	if capacityAh <= 0 {
		return 0
	}
	return math.Abs(current) / capacityAh
}

func EstimateTimeToFull(currentSOC, capacityAh, chargeCurrent float64) float64 {
	if chargeCurrent <= 0 || capacityAh <= 0 {
		return 0
	}
	remainingAh := capacityAh * (100 - currentSOC) / 100
	return remainingAh / chargeCurrent
}

func EstimateTimeToEmpty(currentSOC, capacityAh, dischargeCurrent float64) float64 {
	if dischargeCurrent <= 0 || capacityAh <= 0 {
		return 0
	}
	remainingAh := capacityAh * currentSOC / 100
	return remainingAh / dischargeCurrent
}

type RestPeriod struct {
	StartIdx int
	Duration float64
}

func FindRestPeriods(samples []coulomb.CurrentSample, threshold, minDuration float64) []RestPeriod {
	var periods []RestPeriod
	var current *RestPeriod

	for i, s := range samples {
		isRest := math.Abs(s.Current) <= threshold
		if isRest {
			if current == nil {
				current = &RestPeriod{StartIdx: i}
			}
			current.Duration += s.DT
		} else {
			if current != nil && current.Duration >= minDuration {
				periods = append(periods, *current)
			}
			current = nil
		}
	}
	if current != nil && current.Duration >= minDuration {
		periods = append(periods, *current)
	}
	return periods
}
