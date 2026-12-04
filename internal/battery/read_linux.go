//go:build linux

package battery

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Read lit la première batterie (/sys/class/power_supply, µWh → mWh).
func Read() (Sample, error) {
	s := Sample{T: time.Now()}
	bats, _ := filepath.Glob("/sys/class/power_supply/BAT*")
	if len(bats) == 0 {
		return s, errors.New("aucune batterie")
	}
	num := func(n string) int64 {
		b, _ := os.ReadFile(filepath.Join(bats[0], n))
		v, _ := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
		return v / 1000
	}
	s.RemainingMWh, s.FullMWh, s.DesignMWh, s.RateMW = num("energy_now"), num("energy_full"), num("energy_full_design"), num("power_now")
	st, _ := os.ReadFile(filepath.Join(bats[0], "status"))
	s.OnAC = strings.TrimSpace(string(st)) != "Discharging"
	return s, nil
}
