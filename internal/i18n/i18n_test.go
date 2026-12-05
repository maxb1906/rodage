package i18n

import "testing"

func TestT(t *testing.T) {
	if T(FR, "verdict.pass") != "Réussi" || T(EN, "verdict.pass") != "Passed" {
		t.Fatal()
	}
	if Parse("fr_FR.UTF-8") != FR || Parse("en_US") != EN {
		t.Fatal()
	}
	for k, v := range catalog {
		if v[0] == "" || v[1] == "" || catalogNL[k] == "" || catalogDE[k] == "" {
			t.Errorf("traduction manquante : %s", k)
		}
	}
	for k := range catalogNL {
		if _, ok := catalog[k]; !ok {
			t.Errorf("clé néerlandaise inconnue : %s", k)
		}
	}
	for k := range catalogDE {
		if _, ok := catalog[k]; !ok {
			t.Errorf("clé allemande inconnue : %s", k)
		}
	}
	if Parse("de_DE.UTF-8") != DE || T(DE, "verdict.pass") != "Bestanden" || Parse("es") != EN {
		t.Fatal("allemand")
	}
	if Parse("nl_BE") != NL || T(NL, "verdict.pass") != "Geslaagd" {
		t.Fatal("néerlandais")
	}
}
