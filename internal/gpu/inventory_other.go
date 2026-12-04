//go:build !windows && !linux

package gpu

// Inventory : non pris en charge sur ce système.
func Inventory() []Adapter { return nil }
