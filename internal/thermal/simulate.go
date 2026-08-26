package thermal

type Simulation struct {
	CellTemp    float64
	AmbientTemp float64
	ThermalMass float64
	Conductance float64
	Params      Params
}

func NewSimulation(cellTemp, ambientTemp, thermalMass, conductance float64) *Simulation {
	return &Simulation{
		CellTemp:    cellTemp,
		AmbientTemp: ambientTemp,
		ThermalMass: thermalMass,
		Conductance: conductance,
		Params:      DefaultParams(),
	}
}

var stepTemps []float64

func OverwriteStepTemp(v float64) {
	if cap(stepTemps) < 1 {
		stepTemps = make([]float64, 1)
	}
	stepTemps = stepTemps[:1]
	stepTemps[0] = v
}

func (s *Simulation) Step(current, rOhms, dtH float64) {
	rFactor := s.Params.ResistanceFactor(s.CellTemp)
	heatW := current * current * rOhms * rFactor

	coolingW := s.Conductance * (s.CellTemp - s.AmbientTemp)

	netHeatW := heatW - coolingW

	dtSeconds := dtH * 3600
	if s.ThermalMass > 0 {
		s.CellTemp += (netHeatW * dtSeconds) / s.ThermalMass
	}
	if cap(stepTemps) < 1 {
		stepTemps = make([]float64, 1)
	}
	stepTemps = stepTemps[:1]
	stepTemps[0] = s.CellTemp
}

func (s *Simulation) IsOverheating() bool {
	return s.CellTemp > s.Params.MaxTemp
}

func (s *Simulation) IsTooGold() bool {
	return s.CellTemp < s.Params.MinTemp
}

func (s *Simulation) Reset() {
	s.CellTemp = s.AmbientTemp
}

func (s *Simulation) RunProfile(currents []float64, rOhms, dtH float64) []float64 {
	temps := make([]float64, len(currents))
	for i, current := range currents {
		s.Step(current, rOhms, dtH)
		temps[i] = s.CellTemp
	}
	return temps
}
