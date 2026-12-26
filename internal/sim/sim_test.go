package sim

import (
	"math"
	"testing"
	"time"

	"github.com/mlange-42/ark/ecs"
	"github.com/mlange-42/beecs/globals"
	"github.com/mlange-42/beecs/model"
	"github.com/mlange-42/beecs/obs"
	"github.com/mlange-42/beecs/params"
)

const testDays = 3 * 365

func defaultParams() params.CustomParams {
	return params.CustomParams{Parameters: params.Default()}
}

// The probes must not change the run: same seed, same population every day.
// The recorded history must match the beecs observers.
func TestProbesKeepRunIdentical(t *testing.T) {
	const seed = 42
	r, err := NewRun(defaultParams(), seed)
	if err != nil {
		t.Fatal(err)
	}

	p := defaultParams()
	p.Parameters.Termination.MaxTicks = 0
	p.Parameters.RandomSeed.Seed = seed
	plain := model.Default(&p, nil)
	plain.Initialize()

	cohorts := obs.WorkerCohorts{}
	cohorts.Initialize(plain.World)
	stores := obs.Stores{}
	stores.Initialize(plain.World)
	pop := ecs.GetResource[globals.PopulationStats](plain.World)

	for day := 1; day <= testDays; day++ {
		r.Step()
		plain.Update()
		got := r.History().Day(day)
		if got.Pop != *pop {
			t.Fatalf("day %d: population differs\nwith probes: %+v\nwithout:     %+v", day, got.Pop, *pop)
		}
		c := cohorts.Values(plain.World)
		want := []int{got.Pop.WorkerEggs, got.Pop.WorkerLarvae, got.Pop.WorkerPupae, got.Pop.WorkersInHive, got.Pop.WorkersForagers}
		for i := range want {
			if int(c[i]) != want[i] {
				t.Fatalf("day %d: WorkerCohorts column %d = %v, history %d", day, i, c[i], want[i])
			}
		}
		s := stores.Values(plain.World)
		for i, v := range []float64{got.HoneyKg, got.PollenKg, got.DecentHoneyKg, got.IdealPollenKg} {
			if math.Abs(s[i]-v) > 1e-9 {
				t.Fatalf("day %d: Stores column %d = %v, history %v", day, i, s[i], v)
			}
		}
	}
}

// The daily flows must add up to the change between two days.
func TestFlowsBalance(t *testing.T) {
	r, err := NewRun(defaultParams(), 7)
	if err != nil {
		t.Fatal(err)
	}
	for day := 1; day <= testDays; day++ {
		r.Step()
		prev, cur := r.History().Day(day-1), r.History().Day(day)
		f := &cur.Flows
		a, b := &prev.Pop, &cur.Pop

		check := func(name string, before, after, change int) {
			t.Helper()
			if before+change != after {
				t.Fatalf("day %d: %s: %d + %d != %d (flows %+v)", day, name, before, change, after, *f)
			}
		}
		w, d := Workers, Drones
		check("worker eggs", a.WorkerEggs, b.WorkerEggs, f.Laid[w]-f.DiedEggs[w]-f.Hatched[w]-f.KilledEggs[w])
		check("worker larvae", a.WorkerLarvae, b.WorkerLarvae, f.Hatched[w]-f.DiedLarvae[w]-f.Pupated[w]-f.KilledLarvae[w])
		check("worker pupae", a.WorkerPupae, b.WorkerPupae, f.Pupated[w]-f.DiedPupae[w]-f.Emerged[w]-f.KilledPupae[w])
		check("in-hive workers", a.WorkersInHive, b.WorkersInHive, f.Emerged[w]-f.DiedInHive[w]-f.AgedOut[w]-f.ToForagers)
		check("foragers", a.WorkersForagers, b.WorkersForagers, f.ToForagers-f.ForagersDiedForaging-f.ForagersDiedOther)
		check("drone eggs", a.DroneEggs, b.DroneEggs, f.Laid[d]-f.DiedEggs[d]-f.Hatched[d]-f.KilledEggs[d])
		check("drone larvae", a.DroneLarvae, b.DroneLarvae, f.Hatched[d]-f.DiedLarvae[d]-f.Pupated[d]-f.KilledLarvae[d])
		check("drone pupae", a.DronePupae, b.DronePupae, f.Pupated[d]-f.DiedPupae[d]-f.Emerged[d]-f.KilledPupae[d])
		check("drones", a.DronesInHive, b.DronesInHive, f.Emerged[d]-f.DiedInHive[d]-f.AgedOut[d])

		if diff := prev.Stores.Honey + f.HoneyForaging - f.HoneyConsumed - cur.Stores.Honey; math.Abs(diff) > 1e-6 {
			t.Fatalf("day %d: honey balance off by %v kJ", day, diff)
		}
		if diff := prev.Stores.Pollen + f.PollenForaging - f.PollenConsumed - cur.Stores.Pollen; math.Abs(diff) > 1e-9 {
			t.Fatalf("day %d: pollen balance off by %v g", day, diff)
		}
	}
}

func TestDetailBuffer(t *testing.T) {
	r, err := NewRun(defaultParams(), 1)
	if err != nil {
		t.Fatal(err)
	}
	r.history.detailDays = 10
	for range 30 {
		r.Step()
	}
	h := r.History()
	if h.Len() != 31 {
		t.Fatalf("expected 31 days, got %d", h.Len())
	}
	for i := range h.Len() {
		hasDetail := h.Day(i).Detail != nil
		if want := i > 30-10; hasDetail != want {
			t.Fatalf("day %d: detail kept = %v, want %v", i, hasDetail, want)
		}
	}
}

// Two runs with equal parameters and seed must have identical histories. StepDays stops at its time budget.
func TestEqualRuns(t *testing.T) {
	a, err := NewRun(defaultParams(), 9)
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewRun(defaultParams(), 9)
	if err != nil {
		t.Fatal(err)
	}
	a.StepDays(400, 0)
	b.StepDays(400, time.Nanosecond)
	if n := b.History().Latest(); n >= 400 {
		t.Fatalf("%d days in one nanosecond", n)
	}
	b.StepDays(400-b.History().Latest(), 0)
	if a.History().Len() != 401 || b.History().Len() != 401 {
		t.Fatalf("lengths %d, %d", a.History().Len(), b.History().Len())
	}
	for i := range a.History().Len() {
		da, db := a.History().Day(i), b.History().Day(i)
		if da.Pop != db.Pop || da.Stores != db.Stores || da.Flows != db.Flows {
			t.Fatalf("day %d differs", i)
		}
	}
}
