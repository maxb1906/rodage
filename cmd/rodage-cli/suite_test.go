package main

import (
	"testing"
	"time"

	"github.com/maxb1906/socle/v2/suite/conformance"
)

// TestSuiteConformance vérifie « rodage-cli suite » avec le kit de la suite :
// le profil info, puis un stress interrompu au bout de 3 s (CPU seulement,
// conformément aux limites de la machine de développement).
func TestSuiteConformance(t *testing.T) {
	if testing.Short() {
		t.Skip("compile l'exe")
	}
	exe := conformance.Build(t, ".", "")
	r := conformance.Test(t, conformance.Options{Command: []string{exe}, Tool: "rodage", Profiles: []string{"info"},
		Params: map[string]any{"tests": "cpu", "duration": "1m"}, InterruptProfile: "stress", InterruptAfter: 3 * time.Second})
	if len(r.Results) != 1 || len(r.Results[0].Artifacts) != 2 {
		t.Fatalf("résultat : %+v", r.Results)
	}
	m := r.Manifest
	if p := m.Profile("stress"); p == nil || p.Remote {
		t.Fatal("le stress ne doit jamais être autorisé à distance")
	}
}
