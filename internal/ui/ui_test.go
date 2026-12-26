package ui

import (
	"strings"
	"testing"

	"github.com/mlange-42/beecs/params"
	"github.com/peterpothmann/beecs-ui/internal/sim"
)

func newTestUI(t *testing.T) *UI {
	t.Helper()
	s, err := sim.NewSession([]params.CustomParams{{Parameters: params.Default()}}, 5, 0)
	if err != nil {
		t.Fatal(err)
	}
	u, err := New(s, "default", "parameters")
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func (t *paramsTab) row(path string) *paramRow {
	for _, r := range t.rows {
		if r.f.Path == path {
			return r
		}
	}
	return nil
}

func TestParamsTabEditApplyReset(t *testing.T) {
	u := newTestUI(t)
	tab := u.params
	r := tab.row("Nursing.MaxEggsPerDay")
	if r == nil {
		t.Fatal("row not found")
	}

	tab.update()
	if strings.HasSuffix(r.label.Label, "*") || !r.reset.GetWidget().Disabled {
		t.Fatal("unchanged value is marked")
	}

	tab.step(r, 1)
	tab.update()
	if u.pending.Parameters.Nursing.MaxEggsPerDay != 1700 {
		t.Fatalf("step: %d", u.pending.Parameters.Nursing.MaxEggsPerDay)
	}
	if !strings.HasSuffix(r.label.Label, "*") || r.reset.GetWidget().Disabled {
		t.Fatal("changed value is not marked")
	}
	if !strings.Contains(tab.status.Label, "1 changes are not applied") {
		t.Fatalf("status: %s", tab.status.Label)
	}
	if r.input.GetText() != "1700" || r.slider.Current != r.sliderPos(1700) {
		t.Fatalf("widgets not synced: %q %d", r.input.GetText(), r.slider.Current)
	}

	u.session.StepDays(20)
	u.Restart()
	tab.update()
	if u.session.Latest() != 0 || u.session.Seed() != 5 {
		t.Fatal("apply must restart with the same seed")
	}
	if u.session.Runs()[0].Params.Parameters.Nursing.MaxEggsPerDay != 1700 {
		t.Fatal("apply did not use the pending value")
	}
	if !strings.Contains(tab.status.Label, "running model uses") {
		t.Fatalf("status after apply: %s", tab.status.Label)
	}

	tab.cycleWeather(1)
	tab.cyclePatches(1)
	tab.update()
	if tab.weatherLabel.Label != "Berlin 2001" || tab.patchesLabel.Label == "default" {
		t.Fatalf("presets: %s, %s", tab.weatherLabel.Label, tab.patchesLabel.Label)
	}

	u.pending = u.base
	tab.update()
	if strings.HasSuffix(r.label.Label, "*") {
		t.Fatal("reset all did not reset")
	}
}

func TestLoadParams(t *testing.T) {
	u := newTestUI(t)
	u.loadParams("x.json", []byte(`{"Parameters": {"Nursing": {"MaxEggsPerDay": 900}, "RandomSeed": {"Seed": 77}}}`))
	if u.session.Seed() != 77 || u.session.Runs()[0].Params.Parameters.Nursing.MaxEggsPerDay != 900 {
		t.Fatalf("not loaded: seed %d, %s", u.session.Seed(), u.message)
	}
	// Other values keep the beecs defaults.
	if u.session.Runs()[0].Params.Parameters.Nursing.MaxBroodNurseRatio != 3 {
		t.Fatal("unspecified value changed")
	}

	u.loadParams("bad.json", []byte(`{"Parameters": {"InitialPatches": {"File": "missing.json"}}}`))
	if !strings.Contains(u.message, "missing.json") || u.session.Seed() != 77 {
		t.Fatalf("invalid file must be rejected, message %q", u.message)
	}
}

func TestNumberStep(t *testing.T) {
	for _, c := range []struct{ v, dir, want float64 }{
		{1600, 1, 1700}, {0.15, 1, 0.16}, {0.01, -1, 0.009}, {6.5, 1, 6.6}, {100, -1, 90}, {0, 1, 1},
	} {
		if got := stepNumber(c.v, c.dir); got != c.want {
			t.Errorf("stepNumber(%v, %v) = %v, want %v", c.v, c.dir, got, c.want)
		}
	}
}
