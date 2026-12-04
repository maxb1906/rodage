//go:build windows

package battery

import (
	"errors"
	"time"

	"github.com/maxb1906/socle/v2/winutil"
)

// Read lit la première batterie (WMI root\WMI).
func Read() (Sample, error) {
	s := Sample{T: time.Now()}
	var st []struct {
		RemainingCapacity uint32
		PowerOnline       bool
		DischargeRate     int32
	}
	if err := winutil.WMIQuery(`root\WMI`, "SELECT RemainingCapacity, PowerOnline, DischargeRate FROM BatteryStatus", &st); err != nil {
		return s, err
	}
	if len(st) == 0 {
		return s, errors.New("aucune batterie")
	}
	s.RemainingMWh, s.OnAC, s.RateMW = int64(st[0].RemainingCapacity), st[0].PowerOnline, int64(st[0].DischargeRate)
	var fc []struct{ FullChargedCapacity uint32 }
	if winutil.WMIQuery(`root\WMI`, "SELECT FullChargedCapacity FROM BatteryFullChargedCapacity", &fc) == nil && len(fc) > 0 {
		s.FullMWh = int64(fc[0].FullChargedCapacity)
	}
	var sd []struct{ DesignedCapacity uint32 }
	if winutil.WMIQuery(`root\WMI`, "SELECT DesignedCapacity FROM BatteryStaticData", &sd) == nil && len(sd) > 0 {
		s.DesignMWh = int64(sd[0].DesignedCapacity)
	}
	return s, nil
}
