package main

import (
	"github.com/maxb1906/rodage/internal/engine"
)

// version est injectée à la compilation (-ldflags "-X main.version=1.2.0"),
// convention commune à la suite ; vide, la version du paquet est conservée.
var version = ""

func init() {
	if version != "" {
		engine.Version = version
	}
}
