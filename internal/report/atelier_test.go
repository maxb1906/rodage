package report

import (
	"strings"
	"testing"

	"github.com/maxb1906/rodage/internal/battery"
	"github.com/maxb1906/rodage/internal/gpu"
	"github.com/maxb1906/rodage/internal/i18n"
)

func TestWorkshopEvaluate(t *testing.T) {
	r := &Report{Mode: "atelier", Profile: "atelier", Lang: "fr",
		GPU:     &gpu.Result{Ran: true, Seconds: 30, FPS: 59.6, Checks: 30, BadChecks: 2, BadPixels: 17},
		Battery: &battery.Result{DesignMWh: 50000, FullMWh: 28000, WearPct: 44, EnergyMWh: 5000, Minutes: 30, AvgW: 10, RuntimeMin: 168, RealCapMWh: 35000, Stop: "user"},
		Devices: []Device{{ID: "webcam", Status: "ok"}, {ID: "keyboard", Status: "fail", Note: "touche É"}, {ID: "mic", Status: "skip"}}}
	r.System.Admin = true
	r.Evaluate()
	if r.Verdict != Fail {
		t.Fatal(r.Verdict)
	}
	keys := map[string]Severity{}
	for _, f := range r.Findings {
		keys[f.Key] = f.Severity
		for _, l := range []i18n.Lang{i18n.FR, i18n.NL, i18n.EN, i18n.DE} {
			if txt := f.Text(l); strings.Contains(txt, "%!") || strings.Contains(txt, "dev.") || strings.HasPrefix(txt, "f.") {
				t.Errorf("%s/%s : %q", f.Key, l, txt)
			}
		}
	}
	for k, v := range map[string]Severity{"f.gpu.render": SevFail, "f.bat.wear": SevFail, "f.bat.run": SevInfo, "f.bat.gauge": SevWarn, "f.bat.stop.user": SevInfo, "f.dev.ok": SevOK, "f.dev.fail": SevFail} {
		if keys[k] != v {
			t.Errorf("%s : %v", k, keys[k])
		}
	}
	if len(r.Limitations) != 1 || r.Limitations[0] != "lim.atelier" {
		t.Fatal(r.Limitations)
	}
	ok := &Report{Mode: "atelier", Lang: "en", GPU: &gpu.Result{Ran: true, Seconds: 30, FPS: 60, Checks: 30}, Battery: &battery.Result{DesignMWh: 50000, FullMWh: 47000, WearPct: 6}}
	ok.System.Admin = true
	ok.Evaluate()
	if ok.Verdict != Pass {
		t.Fatal(ok.Verdict, ok.Findings)
	}
}
