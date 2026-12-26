package paramedit

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mlange-42/beecs/params"
	"github.com/peterpothmann/beecs-ui/data"
	"github.com/peterpothmann/beecs-ui/internal/sim"
)

func loadMeta(t *testing.T) *MetaFile {
	t.Helper()
	m, err := ParseMeta(data.ParamsMeta)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// Every editable scalar field must have a doc text, and every non-bool field a unit.
func TestAllFieldsDocumented(t *testing.T) {
	m := loadMeta(t)
	fields := m.Fields()
	if len(fields) < 60 {
		t.Fatalf("only %d editable fields", len(fields))
	}
	for _, f := range fields {
		if f.Doc == "" {
			t.Errorf("%s has no doc", f.Path)
		}
		if f.Unit == "" && !f.IsBool() {
			t.Errorf("%s has no unit", f.Path)
		}
		if f.HasRange && f.Min >= f.Max {
			t.Errorf("%s has an empty range", f.Path)
		}
	}
}

func TestGetSet(t *testing.T) {
	p := params.Default()
	if err := Set(&p, "Nursing.MaxEggsPerDay", 1200); err != nil {
		t.Fatal(err)
	}
	if err := Set(&p, "params.Foragers.FlightVelocity", 7.5); err != nil {
		t.Fatal(err)
	}
	if err := Set(&p, "WorkerMortality.MaxMilage", 700.0); err != nil {
		t.Fatal(err)
	}
	if err := Set(&p, "Nursing.EggNursingLimit", false); err != nil {
		t.Fatal(err)
	}
	if p.Nursing.MaxEggsPerDay != 1200 || p.Foragers.FlightVelocity != 7.5 || p.WorkerMortality.MaxMilage != 700 || p.Nursing.EggNursingLimit {
		t.Fatalf("values not set: %+v %+v", p.Nursing, p.Foragers)
	}
	if err := Set(&p, "Nursing.MaxEggsPerDay", 1.5); err == nil {
		t.Fatal("expected error for a fraction in an int field")
	}
	if _, err := Get(&p, "Nursing.NoSuchField"); err == nil {
		t.Fatal("expected error for unknown field")
	}
}

// Loading, saving and loading again must give the same values.
func TestJSONRoundTrip(t *testing.T) {
	m := loadMeta(t)
	presets, err := LoadPatchPresets(data.Scenarios, "scenarios/patches")
	if err != nil {
		t.Fatal(err)
	}

	p := params.CustomParams{Parameters: params.Default()}
	_ = Set(&p.Parameters, "Nursing.MaxEggsPerDay", 1234)
	_ = Set(&p.Parameters, "Foraging.ProbBase", 0.0123)
	_ = Set(&p.Parameters, "HandlingTime.ConstantHandlingTime", true)
	p.Parameters.RandomSeed.Seed = 99
	ApplyWeather(&p.Parameters, &m.Weather[3])
	ApplyPatches(&p.Parameters, &presets[len(presets)-1])

	js, err := p.ToJSON()
	if err != nil {
		t.Fatal(err)
	}
	q := params.CustomParams{Parameters: params.Default()}
	if err := q.FromJSON(js); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.Parameters, q.Parameters) {
		t.Fatalf("round trip changed parameters\nsaved:  %+v\nloaded: %+v", p.Parameters, q.Parameters)
	}
	if MatchWeather(m.Weather, &q.Parameters) != 3 || MatchPatches(presets, &q.Parameters) != len(presets)-1 {
		t.Fatal("presets not recognized after loading")
	}
	if n := m.CountChanged(&q.Parameters, &p.Parameters); n != 0 {
		t.Fatalf("%d changes after round trip", n)
	}
}

func TestPresetsValid(t *testing.T) {
	m := loadMeta(t)
	presets, err := LoadPatchPresets(data.Scenarios, "scenarios/patches")
	if err != nil {
		t.Fatal(err)
	}
	if presets[0].Name != "default" {
		t.Fatalf("first preset is %s", presets[0].Name)
	}
	def := params.Default()
	if MatchPatches(presets, &def) != 0 {
		t.Fatal("default patches of beecs do not match the default preset")
	}
	if MatchWeather(m.Weather, &def) != 0 {
		t.Fatal("default weather of beecs does not match the first weather preset")
	}
	for _, w := range m.Weather {
		p := params.Default()
		ApplyWeather(&p, &w)
		if err := sim.Validate(&p); err != nil {
			t.Errorf("weather %s: %v", w.Name, err)
		}
	}
	for _, pr := range presets {
		p := params.Default()
		ApplyPatches(&p, &pr)
		if err := sim.Validate(&p); err != nil {
			t.Errorf("patches %s: %v", pr.Name, err)
		}
	}
}

// The example scenarios must load, validate and run.
func TestExamples(t *testing.T) {
	files, err := filepath.Glob("../../examples/*.json")
	if err != nil || len(files) < 3 {
		t.Fatalf("examples not found: %v %v", files, err)
	}
	for _, f := range files {
		p := params.CustomParams{Parameters: params.Default()}
		if err := p.FromJSONFile(f); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		p.Parameters.WorkingDirectory.Path = filepath.Dir(f)
		r, err := sim.NewRun(p, 1)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for range 30 {
			r.Step()
		}
		if r.Err() != nil {
			t.Fatalf("%s: %v", f, r.Err())
		}
	}
}

// The same seed must give the same run.
func TestSameSeedReproducible(t *testing.T) {
	p := params.CustomParams{Parameters: params.Default()}
	a, err := sim.NewRun(p, 123)
	if err != nil {
		t.Fatal(err)
	}
	b, err := sim.NewRun(p, 123)
	if err != nil {
		t.Fatal(err)
	}
	for day := 1; day <= 365; day++ {
		a.Step()
		b.Step()
		if a.History().Day(day).Pop != b.History().Day(day).Pop {
			t.Fatalf("day %d differs", day)
		}
	}
}
