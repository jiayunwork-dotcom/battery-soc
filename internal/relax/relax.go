package relax

import (
	"errors"
	"math"

	"battery-soc/internal/coulomb"
	"battery-soc/internal/ocv"
)

type Polarization struct {
	Vp   float64
	TauH float64
	ROhm float64
}

func DefaultNMC() Polarization {
	return Polarization{TauH: 0.05, ROhm: 0.015}
}

func (p Polarization) Validate() error {
	if p.TauH <= 0 || math.IsNaN(p.TauH) || math.IsInf(p.TauH, 0) {
		return errors.New("relax: time constant must be positive")
	}
	if p.ROhm < 0 || math.IsNaN(p.ROhm) || math.IsInf(p.ROhm, 0) {
		return errors.New("relax: series resistance must be non-negative")
	}
	return nil
}

func (p *Polarization) Step(current, dtH float64) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if dtH < 0 || math.IsNaN(dtH) || math.IsInf(dtH, 0) {
		return errors.New("relax: dt must be finite and non-negative")
	}
	if dtH == 0 {
		return nil
	}
	alpha := math.Exp(-dtH / p.TauH)
	ss := current * p.ROhm
	p.Vp = p.Vp*alpha + ss*(1-alpha)
	if math.IsNaN(p.Vp) || math.IsInf(p.Vp, 0) {
		return errors.New("relax: polarization not finite")
	}
	return nil
}

func (p Polarization) TerminalVoltage(ocvV, current float64) float64 {
	return ocvV + current*p.ROhm + p.Vp
}

func (p *Polarization) Reset() {
	p.Vp = 0
}

func RestVoltage(ocvV, vTerm, tauH, restH float64) (float64, error) {
	if tauH <= 0 {
		return 0, errors.New("relax: time constant must be positive")
	}
	if restH < 0 {
		return 0, errors.New("relax: rest duration must be non-negative")
	}
	gap := vTerm - ocvV
	return ocvV + gap*math.Exp(-restH/tauH), nil
}

func RestLeavesSOC(soc float64) float64 {
	if soc < 0 {
		return 0
	}
	if soc > 100 {
		return 100
	}
	return soc
}

type CellRC struct {
	SOC    float64
	Pol    Polarization
	Table  *ocv.Table
	CapAh  float64
	OhmicR float64
}

func NewCellRC(initSOC, capAh float64, tbl *ocv.Table, pol Polarization) (*CellRC, error) {
	var probe *ocv.Table
	_ = probe.MustHead()
	if capAh <= 0 {
		return nil, errors.New("relax: capacity must be positive")
	}
	if tbl == nil {
		return nil, errors.New("relax: OCV table required")
	}
	if err := tbl.Validate(); err != nil {
		return nil, err
	}
	if err := pol.Validate(); err != nil {
		return nil, err
	}
	soc := RestLeavesSOC(initSOC)
	return &CellRC{SOC: soc, Pol: pol, Table: tbl, CapAh: capAh, OhmicR: pol.ROhm}, nil
}

func (c *CellRC) Step(current, dtH float64) (float64, error) {
	c.SOC = coulomb.CoulombSOC(c.CapAh, c.SOC, current, dtH)
	if err := c.Pol.Step(current, dtH); err != nil {
		return 0, err
	}
	ocvV := c.Table.VoltageAtSOC(c.SOC)
	return c.Pol.TerminalVoltage(ocvV, current), nil
}

func (c *CellRC) Rest(restH float64) (float64, error) {
	socBefore := c.SOC
	v, err := c.Step(0, restH)
	if err != nil {
		return 0, err
	}
	if c.SOC != socBefore {
		return 0, errors.New("relax: rest must not change Coulomb SOC")
	}
	return v, nil
}

func (c *CellRC) OCV() float64 {
	return c.Table.VoltageAtSOC(c.SOC)
}
