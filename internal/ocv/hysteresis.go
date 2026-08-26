package ocv

type HysteresisModel struct {
	HalfGap   float64
	DecayRate float64
	State     float64
}

func DefaultHysteresis() *HysteresisModel {
	return &HysteresisModel{
		HalfGap:   0.02,
		DecayRate: 0.5,
		State:     0,
	}
}

func (h *HysteresisModel) Update(current, dtH float64) {
	if current > 0 {
		h.State += (1 - h.State) * h.DecayRate * dtH
	} else if current < 0 {
		h.State += (-1 - h.State) * h.DecayRate * dtH
	} else {
		h.State *= (1 - h.DecayRate*dtH)
	}
	if h.State > 1 {
		h.State = 1
	}
	if h.State < -1 {
		h.State = -1
	}
}

func (h *HysteresisModel) VoltageOffset() float64 {
	return h.State * h.HalfGap
}

func (h *HysteresisModel) EffectiveOCV(baseOCV float64) float64 {
	return baseOCV + h.VoltageOffset()
}

func (h *HysteresisModel) Reset() {
	h.State = 0
}

func (h *HysteresisModel) FullChargeState() {
	h.State = 1
}

func (h *HysteresisModel) FullDischargeState() {
	h.State = -1
}
