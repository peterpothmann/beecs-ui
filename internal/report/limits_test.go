package report

import (
	"math"
	"testing"

	"github.com/mlange-42/beecs/params"
	"github.com/peterpothmann/beecs-ui/internal/sim"
)

func find(ind []Indicator, name string) *Indicator {
	for i := range ind {
		if ind[i].Name == name {
			return &ind[i]
		}
	}
	return nil
}

// The egg laying indicator must predict the eggs beecs lays, every day.
func TestEggLayingMatchesModel(t *testing.T) {
	p := params.CustomParams{Parameters: params.Default()}
	r, err := sim.NewRun(p, 21)
	if err != nil {
		t.Fatal(err)
	}
	limited := 0
	for day := 1; day <= 2*365; day++ {
		r.Step()
		h := r.History()
		_, nurses, eggs := eggLaying(day, h.Day(day-1), &r.Params.Parameters)
		laid := h.Day(day).Flows.Laid
		if eggs != laid[0]+laid[1] {
			t.Fatalf("day %d: predicted %d eggs, model laid %d", day, eggs, laid[0]+laid[1])
		}
		if !math.IsInf(nurses, 1) && float64(eggs) == math.Round(nurses) {
			limited++
		}
	}
	if limited == 0 {
		t.Fatal("expected some days with egg laying limited by nurses")
	}
}

// The nurse indicator must match the calculation by hand for a recorded day.
func TestNurseIndicatorByHand(t *testing.T) {
	p := params.CustomParams{Parameters: params.Default()}
	r, err := sim.NewRun(p, 4)
	if err != nil {
		t.Fatal(err)
	}
	for range 150 {
		r.Step()
	}
	d := r.History().Day(150)
	n := p.Parameters.Nursing
	byHand := float64(d.Pop.TotalBrood) /
		((float64(d.Pop.WorkersInHive) + float64(d.Pop.WorkersForagers)*n.ForagerNursingContribution) * n.MaxBroodNurseRatio)

	ind := find(Limits(d, r.History().Day(149), &r.Params.Parameters), "Nurses")
	if ind == nil || math.Abs(ind.Value-byHand) > 1e-12 {
		t.Fatalf("indicator %+v, by hand %v", ind, byHand)
	}
	if byHand <= 0 {
		t.Fatal("test day has no brood")
	}
}

// Brood care must use the protein of the day before: starved larvae = ceil(larvae * (1 - protein)).
func TestBroodCareUsesProteinOfDayBefore(t *testing.T) {
	p := params.CustomParams{Parameters: params.Default()}
	r, err := sim.NewRun(p, 5)
	if err != nil {
		t.Fatal(err)
	}
	care := -1
	for i, n := range r.StepNames {
		if n == "BroodCare" {
			care = i
		}
	}
	checked := 0
	for day := 1; day <= 365; day++ {
		r.Step()
		d, prev := r.History().Day(day), r.History().Day(day-1)
		f := &d.Flows
		if f.KilledBrood() == 0 || f.KilledEggs[0]+f.KilledEggs[1]+f.KilledPupae[0]+f.KilledPupae[1] > 0 {
			continue // no killing, or nurse shortage involved
		}
		before := d.Detail.Probes[care]
		larvae := float64(before.Larvae[0] + before.Larvae[1])
		want := int(math.Ceil(larvae * (1 - prev.Stores.ProteinFactorNurses)))
		if f.KilledBrood() != want {
			t.Fatalf("day %d: killed %d, expected %d from %v larvae and protein %v",
				day, f.KilledBrood(), want, larvae, prev.Stores.ProteinFactorNurses)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no day with starving larvae to check")
	}
}

// Without pollen in the patches, the protein indicator must report starving larvae.
func TestProteinIndicatorWithoutPollen(t *testing.T) {
	p := params.CustomParams{Parameters: params.Default()}
	for i := range p.Parameters.InitialPatches.Patches {
		p.Parameters.InitialPatches.Patches[i].ConstantPatch.Pollen = 0
	}
	r, err := sim.NewRun(p, 8)
	if err != nil {
		t.Fatal(err)
	}
	for day := 1; day <= 200; day++ {
		r.Step()
		h := r.History()
		ind := Limits(h.Day(day), h.Day(day-1), &r.Params.Parameters)
		if find(ind, "Protein").Level == LevelBad {
			if find(ind, "Pollen").Level != LevelBad {
				t.Fatalf("day %d: protein drops but pollen store is not empty", day)
			}
			return
		}
	}
	t.Fatal("protein indicator never reported a shortage")
}
