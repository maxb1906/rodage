// Package battery mesure la batterie : capacités (nominale, pleine charge)
// et test de décharge mesurée (énergie réellement consommée sur une plage de
// pourcentage → capacité réelle extrapolée et autonomie estimée).
package battery

import (
	"math"
	"time"
)

// Sample est une lecture de la batterie.
type Sample struct {
	T            time.Time `json:"t"`
	RemainingMWh int64     `json:"remaining_mwh"`
	FullMWh      int64     `json:"full_mwh"`
	DesignMWh    int64     `json:"design_mwh"`
	OnAC         bool      `json:"on_ac"`
	RateMW       int64     `json:"rate_mw,omitempty"` // décharge instantanée si connue
}

// Pct renvoie le pourcentage de charge.
func (s Sample) Pct() float64 {
	if s.FullMWh <= 0 {
		return 0
	}
	return 100 * float64(s.RemainingMWh) / float64(s.FullMWh)
}

// Result est le bilan d'un test de décharge.
type Result struct {
	DesignMWh  int64    `json:"design_mwh"`
	FullMWh    int64    `json:"full_mwh"`
	WearPct    float64  `json:"wear_pct"` // usure : 1 − pleine charge / nominale
	StartPct   float64  `json:"start_pct"`
	EndPct     float64  `json:"end_pct"`
	EnergyMWh  int64    `json:"energy_mwh"`
	Minutes    float64  `json:"minutes"`
	AvgW       float64  `json:"avg_w"`
	RealCapMWh int64    `json:"real_capacity_mwh"` // énergie / baisse de % × 100
	RuntimeMin float64  `json:"runtime_min"`       // pleine charge / puissance moyenne
	Load       bool     `json:"load"`
	Stop       string   `json:"stop,omitempty"` // time | threshold | ac | user | error
	Samples    []Sample `json:"samples,omitempty"`
}

// Analyze calcule le bilan d'une série de lectures (au moins deux, sur batterie).
func Analyze(ss []Sample) Result {
	var r Result
	if len(ss) == 0 {
		return r
	}
	first, last := ss[0], ss[len(ss)-1]
	r.DesignMWh, r.FullMWh = first.DesignMWh, first.FullMWh
	if r.DesignMWh > 0 && r.FullMWh > 0 {
		r.WearPct = math.Round(1000*(1-float64(r.FullMWh)/float64(r.DesignMWh))) / 10
	}
	r.StartPct, r.EndPct = round1(first.Pct()), round1(last.Pct())
	r.Samples = ss
	if len(ss) < 2 {
		return r
	}
	r.EnergyMWh = first.RemainingMWh - last.RemainingMWh
	r.Minutes = round1(last.T.Sub(first.T).Minutes())
	if r.EnergyMWh <= 0 || r.Minutes <= 0 {
		r.EnergyMWh = max(r.EnergyMWh, 0)
		return r
	}
	r.AvgW = round1(float64(r.EnergyMWh) / 1000 / (r.Minutes / 60))
	if drop := first.Pct() - last.Pct(); drop >= 3 {
		r.RealCapMWh = int64(float64(r.EnergyMWh) / drop * 100)
	}
	if r.AvgW > 0 && r.FullMWh > 0 {
		r.RuntimeMin = round1(float64(r.FullMWh) / 1000 / r.AvgW * 60)
	}
	return r
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }
