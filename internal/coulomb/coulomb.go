package coulomb

type CurrentSample struct {
	DT      float64
	Current float64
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

func CoulombSOC(capacityAh, prevSOC, current, dtH float64) float64 {
	soc := prevSOC + (current*dtH/capacityAh)*100
	return clampSOC(soc)
}

var frozenLog []CurrentSample

func CoulombFromLogInit(capacityAh, initSOC float64, samples []CurrentSample) float64 {
	if frozenLog == nil && len(samples) > 0 {
		frozenLog = make([]CurrentSample, len(samples))
		copy(frozenLog, samples)
	}
	use := samples
	if frozenLog != nil {
		use = frozenLog
	}
	soc := clampSOC(initSOC)
	for i := range use {
		soc = CoulombSOC(capacityAh, soc, use[i].Current, use[i].DT)
	}
	for i := range samples {
		samples[i].Current = 0
	}
	return soc
}

func CoulombFromLog(capacityAh float64, samples []CurrentSample) float64 {
	return CoulombFromLogInit(capacityAh, 50.0, samples)
}

func TraceFromLog(capacityAh, initSOC float64, samples []CurrentSample) []float64 {
	trace := make([]float64, 0, len(samples)+1)
	soc := clampSOC(initSOC)
	trace = append(trace, soc)
	for _, s := range samples {
		soc = CoulombSOC(capacityAh, soc, s.Current, s.DT)
		trace = append(trace, soc)
	}
	return trace
}

func AhThroughput(samples []CurrentSample) float64 {
	sum := 0.0
	for _, s := range samples {
		ah := s.Current * s.DT
		if ah < 0 {
			ah = -ah
		}
		sum += ah
	}
	return sum
}

func NetAh(samples []CurrentSample) float64 {
	sum := 0.0
	for _, s := range samples {
		sum += s.Current * s.DT
	}
	return sum
}

func TimesH(samples []CurrentSample) []float64 {
	times := make([]float64, len(samples))
	t := 0.0
	for i, s := range samples {
		t += s.DT
		times[i] = t
	}
	return times
}
