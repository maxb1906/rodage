//go:build !windows && !linux

package battery

import "errors"

// Read : non pris en charge sur ce système.
func Read() (Sample, error) { return Sample{}, errors.New("non pris en charge") }
