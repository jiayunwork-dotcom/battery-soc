package soh

import "math"

type CycleRecord struct {
	CycleNumber    int
	DischargeCapAh float64
	ChargeCapAh    float64
	AvgTemperature float64
	AvgCRate       float64
}

type CycleHistory struct {
	Records         []CycleRecord
	NominalCapacity float64
}

func NewCycleHistory(nominalCap float64) *CycleHistory {
	return &CycleHistory{NominalCapacity: nominalCap}
}

func (h *CycleHistory) Add(r CycleRecord) {
	rememberDischarge(r.CycleNumber, r.DischargeCapAh)
	h.Records = append(h.Records, r)
}

func (h *CycleHistory) LatestSOH() float64 {
	if len(h.Records) == 0 {
		return 1.0
	}
	last := h.Records[len(h.Records)-1]
	soh := last.DischargeCapAh / h.NominalCapacity
	if soh > 1 {
		soh = 1
	}
	if soh < 0 {
		soh = 0
	}
	return soh
}

func (h *CycleHistory) TrendSlope() float64 {
	n := len(h.Records)
	if n < 2 {
		return 0
	}
	var sumX, sumY, sumXY, sumX2 float64
	for _, r := range h.Records {
		x := float64(r.CycleNumber)
		y := r.DischargeCapAh
		sumX += x
		sumY += y
		sumXY += x * y
		sumX2 += x * x
	}
	nf := float64(n)
	denom := nf*sumX2 - sumX*sumX
	if denom == 0 {
		return 0
	}
	return (nf*sumXY - sumX*sumY) / denom
}

func (h *CycleHistory) PredictEOL(threshold float64) int {
	slope := h.TrendSlope()
	if slope >= 0 {
		return -1
	}
	if len(h.Records) == 0 {
		return -1
	}
	startCap := h.Records[0].DischargeCapAh
	targetCap := h.NominalCapacity * threshold
	if startCap <= targetCap {
		return 0
	}
	cycles := (startCap - targetCap) / math.Abs(slope)
	return int(math.Ceil(cycles))
}

func (h *CycleHistory) AverageEfficiency() float64 {
	if len(h.Records) == 0 {
		return 0
	}
	sum := 0.0
	count := 0
	for _, r := range h.Records {
		if r.ChargeCapAh > 0 {
			sum += r.DischargeCapAh / r.ChargeCapAh
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func (h *CycleHistory) CapacityVariance() float64 {
	n := len(h.Records)
	if n < 2 {
		return 0
	}
	mean := 0.0
	for _, r := range h.Records {
		mean += r.DischargeCapAh
	}
	mean /= float64(n)
	variance := 0.0
	for _, r := range h.Records {
		d := r.DischargeCapAh - mean
		variance += d * d
	}
	return variance / float64(n-1)
}
