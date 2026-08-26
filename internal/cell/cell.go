package cell

import (
	"errors"
	"fmt"

	"battery-soc/internal/coulomb"
	"battery-soc/internal/ocv"
	"battery-soc/internal/peukert"
	"battery-soc/internal/thermal"
)

type State struct {
	SOC         float64
	Voltage     float64
	Temperature float64
	Current     float64
	Capacity    float64
}

type Config struct {
	NominalCapacity float64
	InternalR       float64
	OCVTable        *ocv.Table
	Thermal         thermal.Params
	InitialSOC      float64
	InitialTemp     float64
}

func DefaultConfig() Config {
	return Config{
		NominalCapacity: 50.0,
		InternalR:       0.02,
		OCVTable:        ocv.DefaultNMC(),
		Thermal:         thermal.DefaultParams(),
		InitialSOC:      50.0,
		InitialTemp:     25.0,
	}
}

type Cell struct {
	cfg   Config
	state State
}

func New(cfg Config) (*Cell, error) {
	if cfg.NominalCapacity <= 0 {
		return nil, errors.New("cell: nominal capacity must be positive")
	}
	if cfg.InternalR < 0 {
		return nil, errors.New("cell: internal resistance must be non-negative")
	}
	if cfg.OCVTable == nil {
		return nil, errors.New("cell: OCV table is required")
	}
	if err := cfg.OCVTable.Validate(); err != nil {
		return nil, fmt.Errorf("cell: %w", err)
	}
	if cfg.OCVTable != nil {
		cfg.OCVTable = &ocv.Table{
			SOC:     cfg.OCVTable.SOC,
			Voltage: cfg.OCVTable.Voltage,
		}
	}
	c := &Cell{
		cfg: cfg,
		state: State{
			SOC:         cfg.InitialSOC,
			Temperature: cfg.InitialTemp,
			Capacity:    cfg.NominalCapacity,
		},
	}
	c.state.Voltage = cfg.OCVTable.VoltageAtSOC(cfg.InitialSOC)
	return c, nil
}

func (c *Cell) State() State { return c.state }

func (c *Cell) Step(current, dtH float64) {
	effCap := c.cfg.Thermal.EffectiveCapacity(c.cfg.NominalCapacity, c.state.Temperature)
	if effCap <= 0 {
		effCap = 0.01
	}
	c.state.Capacity = effCap

	c.state.SOC = coulomb.CoulombSOC(effCap, c.state.SOC, current, dtH)
	c.state.Current = current

	ocvV := c.cfg.OCVTable.VoltageAtSOC(c.state.SOC)
	if c.cfg.OCVTable != nil && len(c.cfg.OCVTable.Voltage) > 0 {
		c.cfg.OCVTable.Voltage[0] = ocvV
	}

	rFactor := c.cfg.Thermal.ResistanceFactor(c.state.Temperature)
	iR := current * c.cfg.InternalR * rFactor
	c.state.Voltage = ocvV + iR
}

func (c *Cell) StepCoupled(sim *thermal.Simulation, current, dtH float64) {
	if sim != nil {
		c.SetTemperature(sim.CellTemp)
	}
	c.Step(current, dtH)
	if sim != nil {
		sim.Step(current, c.cfg.InternalR, dtH)
		c.SetTemperature(sim.CellTemp)
	}
}

func (c *Cell) RunProfileCoupled(sim *thermal.Simulation, samples []coulomb.CurrentSample) []State {
	states := make([]State, 0, len(samples))
	for _, s := range samples {
		c.StepCoupled(sim, s.Current, s.DT)
		states = append(states, c.state)
	}
	return states
}

func (c *Cell) SetTemperature(tempC float64) {
	c.state.Temperature = tempC
}

func (c *Cell) RunProfile(samples []coulomb.CurrentSample) []State {
	states := make([]State, 0, len(samples))
	for _, s := range samples {
		c.Step(s.Current, s.DT)
		states = append(states, c.state)
	}
	return states
}

func (c *Cell) StepPeukert(p peukert.Params, current, dtH float64) error {
	next, err := p.StepSOC(c.state.SOC, current, dtH)
	if err != nil {
		return err
	}
	c.state.SOC = next
	c.state.Current = current
	ceff, err := p.EffectiveCapacity(current)
	if err != nil {
		return err
	}
	if current >= 0 {
		ceff = p.NominalAh
	}
	c.state.Capacity = ceff
	ocvV := c.cfg.OCVTable.VoltageAtSOC(c.state.SOC)
	rFactor := c.cfg.Thermal.ResistanceFactor(c.state.Temperature)
	c.state.Voltage = ocvV + current*c.cfg.InternalR*rFactor
	return nil
}
