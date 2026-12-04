//go:build windows

package gpu

import (
	"strings"

	"github.com/maxb1906/socle/v2/winutil"
)

// Inventory liste les cartes graphiques (WMI Win32_VideoController).
func Inventory() []Adapter {
	var rows []struct {
		Name                 string
		AdapterRAM           *uint32
		DriverVersion        string
		DriverDate           string
		AdapterCompatibility string
	}
	if err := winutil.WMIQuery("", "SELECT Name, AdapterRAM, DriverVersion, DriverDate, AdapterCompatibility FROM Win32_VideoController", &rows); err != nil {
		return nil
	}
	var out []Adapter
	for _, r := range rows {
		a := Adapter{Name: r.Name, Driver: r.DriverVersion, Vendor: r.AdapterCompatibility}
		if r.AdapterRAM != nil {
			a.VRAMMB = int64(*r.AdapterRAM) >> 20 // plafonné à 4 Go par WMI
		}
		if len(r.DriverDate) >= 8 {
			d := r.DriverDate[:8]
			a.DriverDate = d[:4] + "-" + d[4:6] + "-" + d[6:8]
		}
		if strings.TrimSpace(a.Name) != "" {
			out = append(out, a)
		}
	}
	return out
}
