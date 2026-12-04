//go:build linux

package gpu

import (
	"os"
	"path/filepath"
	"strings"
)

var vendors = map[string]string{"0x8086": "Intel", "0x10de": "NVIDIA", "0x1002": "AMD", "0x1af4": "Virtio", "0x15ad": "VMware"}

// Inventory liste les cartes graphiques (/sys/class/drm).
func Inventory() []Adapter {
	cards, _ := filepath.Glob("/sys/class/drm/card[0-9]")
	var out []Adapter
	for _, c := range cards {
		read := func(n string) string {
			b, _ := os.ReadFile(filepath.Join(c, "device", n))
			return strings.TrimSpace(string(b))
		}
		v, d := read("vendor"), read("device")
		if v == "" {
			continue
		}
		drv, _ := os.Readlink(filepath.Join(c, "device", "driver"))
		out = append(out, Adapter{Name: firstNonEmpty(vendors[v], v) + " " + d, Vendor: vendors[v], Driver: filepath.Base(drv)})
	}
	return out
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
