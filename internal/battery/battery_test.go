package battery

import (
	"testing"
	"time"
)

func TestAnalyze(t *testing.T) {
	t0 := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	ss := []Sample{
		{T: t0, RemainingMWh: 40000, FullMWh: 45000, DesignMWh: 50000},
		{T: t0.Add(15 * time.Minute), RemainingMWh: 37000, FullMWh: 45000, DesignMWh: 50000},
		{T: t0.Add(30 * time.Minute), RemainingMWh: 34000, FullMWh: 45000, DesignMWh: 50000},
	}
	r := Analyze(ss)
	// 6 Wh en 30 min → 12 W ; 45 Wh / 12 W = 225 min ; baisse 13,33 % → 45 Wh réels.
	if r.WearPct != 10 || r.EnergyMWh != 6000 || r.AvgW != 12 || r.RuntimeMin != 225 || r.RealCapMWh != 45000 || r.StartPct != 88.9 || r.EndPct != 75.6 {
		t.Fatalf("%+v", r)
	}
	if r := Analyze(ss[:1]); r.EnergyMWh != 0 || r.WearPct != 10 {
		t.Fatalf("%+v", r)
	}
	// Recharge pendant le test : énergie nulle, pas de division.
	up := []Sample{ss[0], {T: t0.Add(time.Minute), RemainingMWh: 41000, FullMWh: 45000}}
	if r := Analyze(up); r.EnergyMWh != 0 || r.AvgW != 0 {
		t.Fatalf("%+v", r)
	}
	if r := Analyze(nil); r.FullMWh != 0 {
		t.Fatal(r)
	}
}
