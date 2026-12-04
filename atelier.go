package main

import (
	"context"
	"encoding/base64"
	"errors"
	"math"
	"runtime"
	"sync"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/maxb1906/rodage/internal/battery"
	"github.com/maxb1906/rodage/internal/gpu"
	"github.com/maxb1906/rodage/internal/report"
	"github.com/maxb1906/rodage/internal/sysinfo"
)

// Atelier : tests GPU (WebGL2), décharge de batterie et périphériques,
// pilotés depuis l'interface et réunis dans un rapport « atelier ».

type batteryTest struct {
	mu      sync.Mutex
	cancel  context.CancelFunc
	samples []battery.Sample
	result  *battery.Result
	running bool
	load    bool
}

var bat batteryTest

// GPUInventory liste les cartes graphiques.
func (a *App) GPUInventory() []gpu.Adapter { return gpu.Inventory() }

// GPUVerify compare une lecture readPixels (RGBA, base64) au motif attendu ;
// renvoie le nombre de pixels faux.
func (a *App) GPUVerify(frame, w, h int, b64 string) int {
	b, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || w <= 0 || h <= 0 || w*h > 1<<20 {
		return max(w*h, 1)
	}
	return gpu.Verify(w, h, frame, b)
}

// BatteryRead lit l'état de la batterie.
func (a *App) BatteryRead() (battery.Sample, error) { return battery.Read() }

// Bornes du test de décharge.
const (
	batMaxMinutes = 240
	batMinStopPct = 5
	batInterval   = 30 * time.Second
)

// StartBatteryTest lance le test de décharge : sur batterie seulement,
// arrêt à la durée, sous stopPct, au retour du secteur ou à la demande.
func (a *App) StartBatteryTest(minutes, stopPct int, load bool) error {
	if minutes < 5 || minutes > batMaxMinutes || stopPct < batMinStopPct || stopPct > 90 {
		return errors.New("durée 5 à 240 min, seuil 5 à 90 %")
	}
	s, err := battery.Read()
	if err != nil {
		return err
	}
	if s.OnAC {
		return errors.New("débrancher le secteur avant le test")
	}
	if s.Pct() <= float64(stopPct)+5 {
		return errors.New("charge insuffisante pour le test")
	}
	bat.mu.Lock()
	if bat.running {
		bat.mu.Unlock()
		return errors.New("test déjà en cours")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(minutes)*time.Minute)
	bat.cancel, bat.running, bat.samples, bat.result, bat.load = cancel, true, []battery.Sample{s}, nil, load
	bat.mu.Unlock()
	if load {
		spin(ctx, max(1, runtime.NumCPU()/2))
	}
	go a.batteryLoop(ctx, stopPct)
	return nil
}

// spin applique une charge processeur contrôlée (n fils) jusqu'à l'annulation.
func spin(ctx context.Context, n int) {
	for range n {
		go func() {
			x := 1.0
			for ctx.Err() == nil {
				for i := 0; i < 1e6; i++ {
					x = math.Sqrt(x + float64(i))
				}
			}
			_ = x
		}()
	}
}

func (a *App) batteryLoop(ctx context.Context, stopPct int) {
	t := time.NewTicker(batInterval)
	defer t.Stop()
	stop := "time"
	for {
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.Canceled) {
				stop = "user"
			}
			a.finishBattery(stop)
			return
		case <-t.C:
			s, err := battery.Read()
			if err != nil {
				a.finishBattery("error")
				return
			}
			bat.mu.Lock()
			bat.samples = append(bat.samples, s)
			r := battery.Analyze(bat.samples)
			bat.mu.Unlock()
			a.emit("rodage:battery", r)
			switch {
			case s.OnAC:
				a.finishBattery("ac")
				return
			case s.Pct() <= float64(stopPct):
				a.finishBattery("threshold")
				return
			}
		}
	}
}

func (a *App) finishBattery(stop string) {
	bat.mu.Lock()
	if !bat.running {
		bat.mu.Unlock()
		return
	}
	r := battery.Analyze(bat.samples)
	r.Stop, r.Load = stop, bat.load
	bat.result, bat.running = &r, false
	if bat.cancel != nil {
		bat.cancel()
	}
	bat.mu.Unlock()
	a.emit("rodage:battery:done", r)
}

// StopBatteryTest arrête le test de décharge.
func (a *App) StopBatteryTest() {
	bat.mu.Lock()
	c := bat.cancel
	bat.mu.Unlock()
	if c != nil {
		c()
	}
}

// BatteryResult renvoie le dernier résultat (nil si aucun).
func (a *App) BatteryResult() *battery.Result {
	bat.mu.Lock()
	defer bat.mu.Unlock()
	return bat.result
}

func (a *App) emit(name string, v any) {
	if a.ctx != nil {
		wruntime.EventsEmit(a.ctx, name, v)
	}
}

// WorkshopInput est ce que l'interface transmet pour le rapport.
type WorkshopInput struct {
	GPU     *gpu.Result     `json:"gpu"`
	Battery bool            `json:"battery"`
	Devices []report.Device `json:"devices"`
}

// SaveWorkshop construit, évalue et enregistre le rapport « atelier ».
func (a *App) SaveWorkshop(in WorkshopInput) (ReportView, error) {
	r := buildWorkshop(in, string(a.lang), a.BatteryResult())
	if r.GPU == nil && r.Battery == nil && len(r.Devices) == 0 {
		return ReportView{}, errors.New("aucun test d'atelier à enregistrer")
	}
	path, err := a.saveReport(r)
	if err != nil {
		return ReportView{}, err
	}
	return a.view(r, path), nil
}

func buildWorkshop(in WorkshopInput, lang string, b *battery.Result) *report.Report {
	r := &report.Report{Tool: "rodage", Version: version, ID: time.Now().Format("20060102-150405") + "-atl", Created: time.Now(), Lang: lang,
		Mode: "atelier", Profile: "atelier", System: sysinfo.Collect(), Phases: []report.Phase{}, Samples: nil}
	if in.GPU != nil {
		g := *in.GPU
		g.Adapters = gpu.Inventory()
		r.GPU = &g
	}
	if in.Battery && b != nil {
		r.Battery = b
	}
	for _, d := range in.Devices {
		if d.Status == "ok" || d.Status == "fail" {
			r.Devices = append(r.Devices, d)
		}
	}
	r.Evaluate()
	return r
}
