// Package gpu : inventaire des cartes graphiques et vérification du rendu
// du test de charge WebGL2 de l'interface. Le shader de vérification dessine
// un motif entier déterministe (Pattern) ; l'interface relit les pixels
// (readPixels) et Verify les compare à la référence calculée ici.
package gpu

// Adapter est une carte graphique.
type Adapter struct {
	Name       string `json:"name"`
	VRAMMB     int64  `json:"vram_mb,omitempty"`
	Driver     string `json:"driver,omitempty"`
	DriverDate string `json:"driver_date,omitempty"`
	Vendor     string `json:"vendor,omitempty"`
}

// Result est le résultat du test GPU (rempli par l'interface).
type Result struct {
	Adapters  []Adapter `json:"adapters"`
	Renderer  string    `json:"renderer,omitempty"` // WEBGL_debug_renderer_info
	Ran       bool      `json:"ran"`
	Seconds   float64   `json:"seconds"`
	Frames    int       `json:"frames"`
	FPS       float64   `json:"fps"`
	Checks    int       `json:"checks"`     // vérifications de rendu
	BadChecks int       `json:"bad_checks"` // vérifications en erreur
	BadPixels int       `json:"bad_pixels"`
	Lost      bool      `json:"context_lost,omitempty"` // contexte WebGL perdu (TDR)
	Error     string    `json:"error,omitempty"`
}

// Pattern renvoie la couleur attendue du pixel (x, y) à l'image frame.
// Même formule que le shader de vérification (frontend/src/atelier.ts).
func Pattern(x, y, frame int) [3]byte {
	return [3]byte{
		byte((x*7 + y*13 + frame*3) & 255),
		byte((x*11 + y*5 + frame*7) & 255),
		byte((x*3 + y*17 + frame) & 255),
	}
}

// Tolerance : écart admis par composante (arrondis de conversion).
const Tolerance = 2

func diff(a, b byte) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

// Verify compte les pixels faux d'une lecture RGBA w×h (lignes de bas en
// haut, comme readPixels).
func Verify(w, h, frame int, rgba []byte) int {
	if w <= 0 || h <= 0 || len(rgba) < w*h*4 {
		return w * h
	}
	bad := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := rgba[(y*w+x)*4:]
			want := Pattern(x, y, frame)
			if diff(p[0], want[0]) > Tolerance || diff(p[1], want[1]) > Tolerance || diff(p[2], want[2]) > Tolerance {
				bad++
			}
		}
	}
	return bad
}
