package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/maxb1906/socle/suite"

	"github.com/maxb1906/rodage/internal/disk"
	"github.com/maxb1906/rodage/internal/engine"
	"github.com/maxb1906/rodage/internal/i18n"
	"github.com/maxb1906/rodage/internal/report"
	"github.com/maxb1906/rodage/internal/sensors"
	"github.com/maxb1906/rodage/internal/sysinfo"
)

// suiteTool implémente « rodage-cli suite » : le contrat de la console
// Géomètre (github.com/maxb1906/socle/suite). Le profil « info » n'impose
// aucune charge ; le profil « stress » est réservé à la machine locale
// (remote: false) et la console demande une confirmation explicite.
type suiteTool struct{}

func (suiteTool) Manifest() suite.Manifest {
	return suite.Manifest{
		Tool: "rodage", Version: engine.Version, Domain: "materiel", Scope: suite.ScopeMachine,
		Profiles: []suite.Profile{
			{
				ID:        "info",
				Label:     suite.T("Inventaire matériel et état (sans charge)", "Hardware inventory and state (no load)"),
				Admin:     suite.AdminNo,
				Remote:    true,
				DurationS: 10,
				Params:    map[string]any{},
				Footprint: suite.T("Lecture des capteurs et de l'inventaire, aucune charge imposée.", "Reads sensors and inventory, no load applied."),
			},
			{
				ID:        "stress",
				Label:     suite.T("Test de stabilité sous charge (local uniquement)", "Stability test under load (local only)"),
				Admin:     suite.AdminRecommended,
				Remote:    false, // jamais à distance : risque d'arrêt d'un serveur de production
				DurationS: 600,
				Params:    map[string]any{"duration": "10m", "tests": "cpu,ram"},
				Footprint: suite.T("Charge maximale du processeur et de la mémoire pendant toute la durée ; arrêt automatique si la température approche du maximum.",
					"Full CPU and memory load for the whole duration; automatic stop when the temperature nears the maximum."),
			},
		},
		Outputs: []string{"json", "md", "html", "pdf"},
	}
}

func (s suiteTool) Run(ctx context.Context, req *suite.Request, em *suite.Emitter) (*suite.Result, error) {
	lang = i18n.Parse(req.ReportLang)
	if req.Profile == "stress" {
		return s.stress(ctx, req, em)
	}
	return s.info(req, em)
}

func (suiteTool) info(req *suite.Request, em *suite.Emitter) (*suite.Result, error) {
	em.Phase("inventory", suite.T("Inventaire matériel et capteurs", "Hardware inventory and sensors"))
	in := sysinfo.Collect()
	src := sensors.Open()
	defer src.Close()
	si := sensors.Describe(src)
	sample := src.Read()
	devs, _ := disk.ListDevices()
	em.Progress(60)
	b, err := json.MarshalIndent(map[string]any{"system": in, "sensors": si, "sample": sample, "disks": devs}, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(req.Out, "rodage-info.json"), b, 0o644); err != nil {
		return nil, err
	}
	// Fiche Markdown : configuration et état au repos.
	r := &report.Report{System: in, Sensors: si, Mode: "bench", Profile: "bench"}
	var md strings.Builder
	fmt.Fprintf(&md, "# Rodage — %s\n\n| | |\n|---|---|\n", in.Hostname)
	for _, row := range r.ConfigRows(lang) {
		fmt.Fprintf(&md, "| %s | %s |\n", row.K, strings.ReplaceAll(row.V, "|", "/"))
	}
	if !math.IsNaN(sample.CPUTempC) {
		fmt.Fprintf(&md, "| %s | %.0f °C |\n", i18n.T(lang, "r.temp"), sample.CPUTempC)
	}
	if !math.IsNaN(sample.FreqMHz) {
		fmt.Fprintf(&md, "| %s | %.0f MHz |\n", i18n.T(lang, "r.freq"), sample.FreqMHz)
	}
	md.WriteString("\n")
	for _, d := range devs {
		fmt.Fprintf(&md, "- %s %s (%s)\n", d.Name, d.Model, d.Bus)
	}
	if err := os.WriteFile(filepath.Join(req.Out, "rodage-info.md"), []byte(md.String()), 0o644); err != nil {
		return nil, err
	}
	res := &suite.Result{Host: suite.Host{Name: in.Hostname, OS: strings.TrimSpace(in.OS + " " + in.OSVersion)}}
	add := func(f suite.Finding) {
		f.Ref = "rodage-info.md"
		res.Counts.Add(f.Severity)
		res.Findings = append(res.Findings, f)
		em.Finding(f)
	}
	tj := si.TjMax
	if !math.IsNaN(sample.CPUTempC) && !math.IsNaN(tj) && tj > 0 && sample.CPUTempC >= tj-25 {
		add(suite.Finding{ID: "ROD-IDLE-TEMP", Severity: suite.SevMedium, Params: map[string]string{"temp": fmt.Sprintf("%.0f", sample.CPUTempC), "tjmax": fmt.Sprintf("%.0f", tj)},
			Title: suite.T(fmt.Sprintf("Processeur chaud au repos : %.0f °C (maximum %.0f °C)", sample.CPUTempC, tj), fmt.Sprintf("CPU hot at idle: %.0f °C (maximum %.0f °C)", sample.CPUTempC, tj)),
			Hint:  suite.T("Vérifier la ventilation, la poussière et la pâte thermique ; lancer un test de stabilité en local.", "Check cooling, dust and thermal paste; run a local stability test.")})
	}
	th := sample.Throttle
	if th.Thermal || th.Prochot || th.VRM || (th.LimitPct > 0 && th.LimitPct < 90) {
		add(suite.Finding{ID: "ROD-IDLE-THROTTLE", Severity: suite.SevMedium,
			Title: suite.T("Bridage du processeur constaté au repos", "CPU throttling observed at idle"),
			Hint:  suite.T("Bridage thermique ou électrique sans charge : refroidissement ou alimentation à vérifier.", "Thermal or power throttling without load: check cooling or power supply.")})
	}
	if in.RAMTotal > 0 && in.RAMAvailable*10 < in.RAMTotal {
		add(suite.Finding{ID: "ROD-RAM-LOW", Severity: suite.SevLow,
			Title: suite.T("Mémoire disponible faible (moins de 10 %)", "Low available memory (under 10%)")})
	}
	if si.Level == sensors.LevelNone {
		res.Gaps = append(res.Gaps, suite.Gap{Reason: suite.GapUnavailable, Impact: suite.T(
			"Capteurs de température et de fréquence indisponibles sur cette machine : état thermique non vérifié.",
			"Temperature and frequency sensors unavailable on this machine: thermal state not checked.")})
	}
	ram := fmt.Sprintf("%.1f", float64(in.RAMTotal)/(1<<30))
	res.Summary = suite.T(
		fmt.Sprintf("%s — %s, %d cœurs logiques, %s Go de RAM, %d disque(s). %d point(s) d'attention au repos.", in.Hostname, in.CPUModel, in.LogicalCPUs, ram, len(devs), len(res.Findings)),
		fmt.Sprintf("%s — %s, %d logical cores, %s GB RAM, %d disk(s). %d finding(s) at idle.", in.Hostname, in.CPUModel, in.LogicalCPUs, ram, len(devs), len(res.Findings)))
	return res, nil
}

func (suiteTool) stress(ctx context.Context, req *suite.Request, em *suite.Emitter) (*suite.Result, error) {
	p := engine.DefaultPlan(engine.ModeStress, engine.ProfileCustom)
	p.Duration = req.ParamDuration("duration", 10*time.Minute)
	set := map[string]bool{}
	for _, t := range req.ParamList("tests") {
		set[t] = true
	}
	// Jamais de disque brut ni de test réseau en mode suite.
	p.CPU, p.RAM, p.Disk, p.Net = set["cpu"], set["ram"], set["disk"], false
	p.DiskDir = filepath.Join(req.Data, "tmp")
	p.Lang = string(lang)
	if err := p.Validate(); err != nil {
		return nil, err
	}
	rep, err := engine.Run(ctx, p, func(e engine.Event) {
		switch e.Kind {
		case "phase":
			em.Phase(e.Phase, suite.T(e.Phase, e.Phase))
		case "progress", "sample":
			em.Progress(int(e.Fraction * 100))
		case "log":
			em.Info(e.Message)
		}
	})
	if err != nil {
		return nil, err
	}
	base := filepath.Join(req.Out, "rodage-"+rep.ID)
	if err := rep.Save(base + ".json"); err != nil {
		return nil, err
	}
	for ext, w := range map[string]func(*os.File) error{
		".html": func(f *os.File) error { return rep.WriteHTML(f, lang) },
		".pdf":  func(f *os.File) error { return rep.WritePDF(f, lang) },
	} {
		f, err := os.Create(base + ext)
		if err != nil {
			return nil, err
		}
		err = w(f)
		f.Close()
		if err != nil {
			em.Warn(ext + ": " + err.Error())
			os.Remove(base + ext)
		}
	}
	res := &suite.Result{Host: suite.Host{Name: rep.System.Hostname}}
	for i, f := range rep.Findings {
		sev := map[report.Severity]suite.Severity{report.SevFail: suite.SevHigh, report.SevWarn: suite.SevMedium, report.SevInfo: suite.SevInfo}[f.Severity]
		if sev == "" {
			continue
		}
		sf := suite.Finding{ID: fmt.Sprintf("ROD-%s-%d", strings.ToUpper(f.Component), i+1), Severity: sev, TitleKey: f.Key,
			Title: suite.T(i18n.T(i18n.FR, "comp."+f.Component)+" : "+f.Text(i18n.FR), i18n.T(i18n.EN, "comp."+f.Component)+": "+f.Text(i18n.EN)),
			Ref:   "rodage-" + rep.ID + ".html"}
		res.Counts.Add(sev)
		res.Findings = append(res.Findings, sf)
		em.Finding(sf)
	}
	v := string(rep.Verdict)
	res.Summary = suite.T(i18n.T(i18n.FR, "verdict."+v)+" — "+i18n.T(i18n.FR, "verdict."+v+".long"), i18n.T(i18n.EN, "verdict."+v)+" — "+i18n.T(i18n.EN, "verdict."+v+".long"))
	switch rep.Verdict {
	case report.Pass:
		res.Status = suite.StatusOK
	case report.Warn:
		res.Status = suite.StatusWarn
	case report.Fail:
		res.Status = suite.StatusFail
	default:
		res.Status = suite.StatusPartial
	}
	return res, nil
}
