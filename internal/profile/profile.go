package profile

import "battery-soc/internal/coulomb"

func CC(current, dtH float64, steps int) []coulomb.CurrentSample {
	samples := make([]coulomb.CurrentSample, steps)
	for i := range samples {
		samples[i] = coulomb.CurrentSample{DT: dtH, Current: current}
	}
	return samples
}

func CCCV(ccCurrent float64, ccSteps, cvSteps int, dtH float64) []coulomb.CurrentSample {
	samples := make([]coulomb.CurrentSample, 0, ccSteps+cvSteps)
	for i := 0; i < ccSteps; i++ {
		samples = append(samples, coulomb.CurrentSample{DT: dtH, Current: ccCurrent})
	}
	for i := 0; i < cvSteps; i++ {
		frac := 1 - float64(i+1)/float64(cvSteps)
		samples = append(samples, coulomb.CurrentSample{DT: dtH, Current: ccCurrent * frac})
	}
	return samples
}

func PulsedDischarge(highCurrent, dtH float64, pulses int, restSteps int) []coulomb.CurrentSample {
	var samples []coulomb.CurrentSample
	for p := 0; p < pulses; p++ {
		samples = append(samples, coulomb.CurrentSample{DT: dtH, Current: -highCurrent})
		for r := 0; r < restSteps; r++ {
			samples = append(samples, coulomb.CurrentSample{DT: dtH, Current: 0})
		}
	}
	return samples
}

func DriveCycle(maxCurrent, dtH float64, cycles int) []coulomb.CurrentSample {
	var samples []coulomb.CurrentSample
	for c := 0; c < cycles; c++ {
		for i := 0; i < 3; i++ {
			samples = append(samples, coulomb.CurrentSample{DT: dtH, Current: -maxCurrent})
		}
		for i := 0; i < 5; i++ {
			samples = append(samples, coulomb.CurrentSample{DT: dtH, Current: -maxCurrent * 0.3})
		}
		for i := 0; i < 2; i++ {
			samples = append(samples, coulomb.CurrentSample{DT: dtH, Current: maxCurrent * 0.2})
		}
	}
	return samples
}

func Rest(dtH float64, steps int) []coulomb.CurrentSample {
	samples := make([]coulomb.CurrentSample, steps)
	for i := range samples {
		samples[i] = coulomb.CurrentSample{DT: dtH, Current: 0}
	}
	return samples
}

func Concat(profiles ...[]coulomb.CurrentSample) []coulomb.CurrentSample {
	var total int
	for _, p := range profiles {
		total += len(p)
	}
	out := make([]coulomb.CurrentSample, 0, total)
	for _, p := range profiles {
		out = append(out, p...)
	}
	return out
}

func TotalCharge(samples []coulomb.CurrentSample) float64 {
	total := 0.0
	for _, s := range samples {
		total += s.Current * s.DT
	}
	return total
}

func TotalEnergy(samples []coulomb.CurrentSample, nominalV float64) float64 {
	energy := 0.0
	for _, s := range samples {
		energy += s.Current * s.DT * nominalV
	}
	return energy
}

func Duration(samples []coulomb.CurrentSample) float64 {
	total := 0.0
	for _, s := range samples {
		total += s.DT
	}
	return total
}
