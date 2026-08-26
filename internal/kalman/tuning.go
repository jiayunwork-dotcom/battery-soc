package kalman

type TunedEKF struct {
	SOC float64
	P   float64
	Q   float64
	R   float64
}

type TuningParams struct {
	InitSOC float64
	InitP   float64
	Q       float64
	R       float64
}

func DefaultTuning() TuningParams {
	return TuningParams{
		InitSOC: 50.0,
		InitP:   1.0,
		Q:       0.01,
		R:       0.5,
	}
}

func NewTunedEKF(params TuningParams) *TunedEKF {
	return &TunedEKF{
		SOC: params.InitSOC,
		P:   params.InitP,
		Q:   params.Q,
		R:   params.R,
	}
}

func (f *TunedEKF) Predict(current, dtH, capacityAh float64) {
	f.SOC += (current * dtH / capacityAh) * 100
	f.P += f.Q
}

func (f *TunedEKF) Update(z float64) float64 {
	K := f.P / (f.P + f.R)
	f.SOC += K * (z - f.SOC)
	f.P = (1 - K) * f.P
	if f.SOC < 0 {
		f.SOC = 0
	}
	if f.SOC > 100 {
		f.SOC = 100
	}
	return f.SOC
}

func (f *TunedEKF) Step(z, current, dtH, capacityAh float64) float64 {
	f.Predict(current, dtH, capacityAh)
	return f.Update(z)
}

func (f *TunedEKF) Gain() float64 {
	return f.P / (f.P + f.R)
}

func (f *TunedEKF) Innovation(z float64) float64 {
	return z - f.SOC
}
