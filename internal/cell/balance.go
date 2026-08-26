package cell

import "battery-soc/internal/coulomb"

type BalanceStrategy int

const (
	NoBalance BalanceStrategy = iota
	PassiveBalance
	ActiveBalance
)

type BalanceConfig struct {
	Strategy    BalanceStrategy
	Threshold   float64
	BalanceCurr float64
	BalanceTime float64
}

func DefaultBalanceConfig() BalanceConfig {
	return BalanceConfig{
		Strategy:    PassiveBalance,
		Threshold:   2.0,
		BalanceCurr: 0.1,
		BalanceTime: 0.01,
	}
}

func Balance(p *Pack, cfg BalanceConfig) int {
	if cfg.Strategy == NoBalance || len(p.Cells) < 2 {
		return 0
	}

	minSOC := p.MinSOC()
	count := 0

	switch cfg.Strategy {
	case PassiveBalance:
		for _, c := range p.Cells {
			if c.State().SOC > minSOC+cfg.Threshold {
				c.Step(-cfg.BalanceCurr, cfg.BalanceTime)
				count++
			}
		}
	case ActiveBalance:
		maxSOC := p.MaxSOC()
		if maxSOC-minSOC < cfg.Threshold {
			return 0
		}
		var highest, lowest *Cell
		for _, c := range p.Cells {
			if c.State().SOC == maxSOC && highest == nil {
				highest = c
			}
			if c.State().SOC == minSOC && lowest == nil {
				lowest = c
			}
		}
		if highest != nil && lowest != nil {
			highest.Step(-cfg.BalanceCurr, cfg.BalanceTime)
			lowest.Step(cfg.BalanceCurr, cfg.BalanceTime)
			count = 2
		}
	}
	return count
}

func BalanceUntilConverged(p *Pack, cfg BalanceConfig, maxIterations int) int {
	total := 0
	for i := 0; i < maxIterations; i++ {
		if p.Imbalance() <= cfg.Threshold {
			break
		}
		n := Balance(p, cfg)
		if n == 0 {
			break
		}
		total += n
	}
	return total
}

func PackSOCAfterBalance(p *Pack, samples []coulomb.CurrentSample, cfg BalanceConfig, balanceEvery int) float64 {
	for i, s := range samples {
		p.Step(s.Current, s.DT)
		if balanceEvery > 0 && (i+1)%balanceEvery == 0 {
			Balance(p, cfg)
		}
	}
	return p.MinSOC()
}
