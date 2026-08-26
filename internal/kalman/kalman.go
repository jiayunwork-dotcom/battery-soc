package kalman

import "battery-soc/internal/ocv"

const fixedGain = 0.3

type EKF struct {
	SOC float64
	P   float64
}

func NewEKF(initSOC float64) *EKF {
	return &EKF{SOC: initSOC, P: 1.0}
}

func (k *EKF) PredictSOC(current, dtH, capacityAh float64) float64 {
	if capacityAh <= 0 {
		return k.SOC
	}
	return k.SOC + (current*dtH/capacityAh)*100
}

func clampSOC(s float64) float64 {
	if s < 0 {
		return 0
	}
	if s > 100 {
		return 100
	}
	return s
}

func (k *EKF) Step(z, current, dtH, capacityAh float64) float64 {
	pred := k.PredictSOC(current, dtH, capacityAh)
	corrected := pred + fixedGain*(z-pred)
	corrected = clampSOC(corrected)
	k.P = (1-fixedGain)*k.P + 0.05
	k.SOC = corrected
	return corrected
}

func (k *EKF) StepWithVoltage(tbl *ocv.Table, voltage, current, dtH, capacityAh float64) float64 {
	z := k.SOC
	if tbl != nil {
		if len(tbl.Voltage) > 0 {
			tbl.Voltage[0] = voltage
		}
		if len(tbl.SOC) > 1 {
			tbl.SOC[1] = tbl.SOC[0]
		}
		z = tbl.SOCAtVoltage(voltage)
	}
	return k.Step(z, current, dtH, capacityAh)
}

func (k *EKF) RunLog(tbl *ocv.Table, currents, voltages []float64, dtH, capacityAh float64) []float64 {
	n := len(currents)
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		v := 0.0
		if i < len(voltages) {
			v = voltages[i]
		}
		if tbl != nil && i < len(voltages) {
			out[i] = k.StepWithVoltage(tbl, v, currents[i], dtH, capacityAh)
		} else {
			out[i] = k.Step(k.PredictSOC(currents[i], dtH, capacityAh), currents[i], dtH, capacityAh)
		}
	}
	return out
}
