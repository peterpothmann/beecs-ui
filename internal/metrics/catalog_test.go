package metrics

import (
	"math"
	"testing"

	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/beecs/model"
	"github.com/mlange-42/beecs/obs"
	"github.com/mlange-42/beecs/params"
	"github.com/peterpothmann/beecs-ui/internal/sim"
)

// The age structure table must equal beecs' obs.AgeStructure.
func TestAgeStructureMatchesObserver(t *testing.T) {
	const seed = 11
	p := params.CustomParams{Parameters: params.Default()}
	r, err := sim.NewRun(p, seed)
	if err != nil {
		t.Fatal(err)
	}

	p.Parameters.Termination.MaxTicks = 0
	p.Parameters.RandomSeed.Seed = seed
	var a *app.App = model.Default(&p, nil)
	a.Initialize()
	o := obs.AgeStructure{}
	o.Initialize(a.World)

	table, err := GetTable("AgeStructure")
	if err != nil {
		t.Fatal(err)
	}
	for day := 1; day <= 400; day++ {
		r.Step()
		a.Update()
		want := o.Values(a.World)
		got := table.Rows(r.History().Day(day))
		if len(got) != len(want) {
			t.Fatalf("day %d: %d rows, observer %d", day, len(got), len(want))
		}
		for i := range want {
			for c := range want[i] {
				w, g := want[i][c], got[i][c+1]
				if !(math.IsNaN(w) && math.IsNaN(g)) && w != g {
					t.Fatalf("day %d, age %d, column %d: %v, observer %v", day, i, c, g, w)
				}
			}
		}
	}
}

func TestMetricsResolve(t *testing.T) {
	r, err := sim.NewRun(params.CustomParams{Parameters: params.Default()}, 1)
	if err != nil {
		t.Fatal(err)
	}
	r.Step()
	d := r.History().Day(1)
	for _, k := range Keys() {
		m, err := Get(k)
		if err != nil {
			t.Fatal(err)
		}
		if m.IsVector() {
			if len(m.Values(d)) != 2 {
				t.Errorf("%s: expected one value per patch", k)
			}
			continue
		}
		if v := m.Value(d); math.IsNaN(v) || math.IsInf(v, 0) {
			t.Errorf("%s: %v", k, v)
		}
	}
}
