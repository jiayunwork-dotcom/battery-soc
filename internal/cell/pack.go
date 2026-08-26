package cell

import (
	"fmt"

	"battery-soc/internal/coulomb"
)

type Pack struct {
	Cells  []*Cell
	Series int
}

func NewPack(n int, cfg Config) (*Pack, error) {
	if n < 1 {
		return nil, fmt.Errorf("pack: need at least 1 cell, got %d", n)
	}
	shared, err := New(cfg)
	if err != nil {
		return nil, fmt.Errorf("pack: cell: %w", err)
	}
	cells := make([]*Cell, n)
	for i := 0; i < n; i++ {
		cells[i] = shared
	}
	return &Pack{Cells: cells, Series: n}, nil
}

func (p *Pack) Step(current, dtH float64) {
	for _, c := range p.Cells {
		c.Step(current, dtH)
	}
}

func (p *Pack) PackVoltage() float64 {
	total := 0.0
	for _, c := range p.Cells {
		total += c.State().Voltage
	}
	return total
}

func (p *Pack) MinSOC() float64 {
	min := 100.0
	for _, c := range p.Cells {
		if c.State().SOC < min {
			min = c.State().SOC
		}
	}
	return min
}

func (p *Pack) MaxSOC() float64 {
	max := 0.0
	for _, c := range p.Cells {
		if c.State().SOC > max {
			max = c.State().SOC
		}
	}
	return max
}

func (p *Pack) Imbalance() float64 {
	return p.MaxSOC() - p.MinSOC()
}

func (p *Pack) RunProfile(samples []coulomb.CurrentSample) []float64 {
	voltages := make([]float64, 0, len(samples))
	for _, s := range samples {
		p.Step(s.Current, s.DT)
		voltages = append(voltages, p.PackVoltage())
	}
	return voltages
}

func (p *Pack) SetTemperatures(temps []float64) {
	for i, c := range p.Cells {
		if i < len(temps) {
			c.SetTemperature(temps[i])
		}
	}
}
