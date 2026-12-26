package sim

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/ark-tools/resource"
	"github.com/mlange-42/ark/ecs"
	"github.com/mlange-42/beecs/comp"
	"github.com/mlange-42/beecs/globals"
	"github.com/mlange-42/beecs/params"
	"github.com/mlange-42/beecs/sys"
)

type stepKind int

const (
	stepOther stepKind = iota
	stepMortalityCohorts
	stepAgeCohorts
	stepEggLaying
	stepTransitionForagers
	stepBroodCare
	stepForaging
	stepMortalityForagers
	stepHoneyConsumption
	stepPollenConsumption
)

func kindOf(s app.System) stepKind {
	switch s.(type) {
	case *sys.MortalityCohorts:
		return stepMortalityCohorts
	case *sys.AgeCohorts:
		return stepAgeCohorts
	case *sys.EggLaying:
		return stepEggLaying
	case *sys.TransitionForagers:
		return stepTransitionForagers
	case *sys.BroodCare:
		return stepBroodCare
	case *sys.Foraging:
		return stepForaging
	case *sys.MortalityForagers:
		return stepMortalityForagers
	case *sys.HoneyConsumption:
		return stepHoneyConsumption
	case *sys.PollenConsumption:
		return stepPollenConsumption
	}
	return stepOther
}

// systemName returns the type name of a system without package path and pointer, e.g. "EggLaying".
func systemName(s app.System) string {
	n := fmt.Sprintf("%T", s)
	n = strings.TrimPrefix(n, "*")
	if i := strings.LastIndex(n, "."); i >= 0 {
		n = n[i+1:]
	}
	return n
}

type patchMap = ecs.Map9[comp.Coords, comp.PatchDistance, comp.Resource, comp.PatchProperties,
	comp.HandlingTime, comp.Trip, comp.Mortality, comp.Dance, comp.Visits]

// recorder reads the model world. Probes write into states, snapshot reads a complete Day.
type recorder struct {
	kinds  []stepKind
	states []State

	tick       *resource.Tick
	eggs       *globals.Eggs
	larvae     *globals.Larvae
	pupae      *globals.Pupae
	inHive     *globals.InHive
	newCohorts *globals.NewCohorts
	stores     *globals.Stores
	aff        *globals.AgeFirstForaging
	pop        *globals.PopulationStats
	cons       *globals.ConsumptionStats
	period     *globals.ForagingPeriod
	foraging   *globals.ForagingStats

	squadron    int
	honeyEnergy float64 // [kJ/g]
	maxAge      int

	foragers *ecs.Filter0
	ages     *ecs.Filter1[comp.Age]
	patches  []ecs.Entity
	patchMap *patchMap
}

func newRecorder(systems []app.System) *recorder {
	r := &recorder{
		kinds:  make([]stepKind, len(systems)),
		states: make([]State, len(systems)+1),
	}
	for i, s := range systems {
		r.kinds[i] = kindOf(s)
	}
	return r
}

// init gets the resources after the model is initialized.
func (r *recorder) init(w *ecs.World) {
	r.tick = ecs.GetResource[resource.Tick](w)
	r.eggs = ecs.GetResource[globals.Eggs](w)
	r.larvae = ecs.GetResource[globals.Larvae](w)
	r.pupae = ecs.GetResource[globals.Pupae](w)
	r.inHive = ecs.GetResource[globals.InHive](w)
	r.newCohorts = ecs.GetResource[globals.NewCohorts](w)
	r.stores = ecs.GetResource[globals.Stores](w)
	r.aff = ecs.GetResource[globals.AgeFirstForaging](w)
	r.pop = ecs.GetResource[globals.PopulationStats](w)
	r.cons = ecs.GetResource[globals.ConsumptionStats](w)
	r.period = ecs.GetResource[globals.ForagingPeriod](w)
	r.foraging = ecs.GetResource[globals.ForagingStats](w)

	r.squadron = ecs.GetResource[params.Foragers](w).SquadronSize
	r.honeyEnergy = ecs.GetResource[params.EnergyContent](w).Honey
	r.maxAge = ecs.GetResource[params.WorkerDevelopment](w).MaxLifespan

	r.foragers = ecs.NewFilter0(w).With(ecs.C[comp.Age]())
	r.ages = ecs.NewFilter1[comp.Age](w)
	r.patchMap = ecs.NewMap9[comp.Coords, comp.PatchDistance, comp.Resource, comp.PatchProperties,
		comp.HandlingTime, comp.Trip, comp.Mortality, comp.Dance, comp.Visits](w)

	q := ecs.NewFilter1[comp.Coords](w).Query()
	for q.Next() {
		r.patches = append(r.patches, q.Entity())
	}
	slices.SortFunc(r.patches, func(a, b ecs.Entity) int { return int(a.ID()) - int(b.ID()) })
}

func (r *recorder) capture(i int) { r.states[i] = r.state() }

func last(c []int) int { return c[len(c)-1] }

func sum(c []int) int {
	n := 0
	for _, v := range c {
		n += v
	}
	return n
}

func (r *recorder) state() State {
	q := r.foragers.Query()
	squadrons := q.Count()
	q.Close()
	return State{
		Eggs:        [2]int{sum(r.eggs.Workers), sum(r.eggs.Drones)},
		Larvae:      [2]int{sum(r.larvae.Workers), sum(r.larvae.Drones)},
		Pupae:       [2]int{sum(r.pupae.Workers), sum(r.pupae.Drones)},
		InHive:      [2]int{sum(r.inHive.Workers), sum(r.inHive.Drones)},
		EggsLast:    [2]int{last(r.eggs.Workers), last(r.eggs.Drones)},
		LarvaeLast:  [2]int{last(r.larvae.Workers), last(r.larvae.Drones)},
		PupaeLast:   [2]int{last(r.pupae.Workers), last(r.pupae.Drones)},
		InHiveLast:  [2]int{last(r.inHive.Workers), last(r.inHive.Drones)},
		Foragers:    squadrons * r.squadron,
		NewForagers: r.newCohorts.Foragers * r.squadron,
		NewInHive:   [2]int{r.newCohorts.IHbees, r.newCohorts.Drones},
		Honey:       r.stores.Honey,
		Pollen:      r.stores.Pollen,
		Aff:         r.aff.Aff,
	}
}

// snapshot reads the complete state at the end of a day.
// With withProbes, the probe states of the day are copied into the detail.
func (r *recorder) snapshot(index int, withProbes bool) Day {
	kg := 0.001 / r.honeyEnergy
	d := Day{
		Index:            index,
		Pop:              *r.pop,
		Stores:           *r.stores,
		HoneyKg:          r.stores.Honey * kg,
		DecentHoneyKg:    r.stores.DecentHoney * kg,
		PollenKg:         r.stores.Pollen * 0.001,
		IdealPollenKg:    r.stores.IdealPollen * 0.001,
		Aff:              r.aff.Aff,
		ForagingHours:    float64(r.period.SecondsToday) / 3600,
		HoneyConsumption: r.cons.HoneyDaily,
		PatchNectar:      make([]float32, len(r.patches)),
		PatchPollen:      make([]float32, len(r.patches)),
	}

	det := &DayDetail{
		Eggs:   [2][]int{slices.Clone(r.eggs.Workers), slices.Clone(r.eggs.Drones)},
		Larvae: [2][]int{slices.Clone(r.larvae.Workers), slices.Clone(r.larvae.Drones)},
		Pupae:  [2][]int{slices.Clone(r.pupae.Workers), slices.Clone(r.pupae.Drones)},
		InHive: [2][]int{slices.Clone(r.inHive.Workers), slices.Clone(r.inHive.Drones)},
		Rounds: slices.Clone(r.foraging.Rounds),
	}
	if withProbes {
		det.Probes = slices.Clone(r.states)
		for i, k := range r.kinds {
			addFlows(&d.Flows, k, &r.states[i], &r.states[i+1])
		}
	}
	d.Rounds = len(r.foraging.Rounds)

	det.ForagerAges = make([]int, r.maxAge+1)
	q := r.ages.Query()
	for q.Next() {
		a := q.Get()
		age := int(r.tick.Tick) - a.DayOfBirth
		if age >= 0 && age < len(det.ForagerAges) {
			det.ForagerAges[age] += r.squadron
		}
	}

	det.Patches = make([]Patch, len(r.patches))
	for i, e := range r.patches {
		co, dist, res, props, ht, trip, mort, dance, vis := r.patchMap.Get(e)
		p := Patch{
			ID: i, X: co.X, Y: co.Y, Dist: dist.DistToColony,
			Nectar: res.Nectar * 1e-6, MaxNectar: res.MaxNectar * 1e-6,
			Pollen: res.Pollen, MaxPollen: res.MaxPollen,
			NectarConcentration:  props.NectarConcentration,
			DetectionProbability: props.DetectionProbability,
			EnergyEfficiency:     res.EnergyEfficiency,
			HandlingNectar:       ht.Nectar, HandlingPollen: ht.Pollen,
			TripNectar: trip.DurationNectar, TripPollen: trip.DurationPollen,
			CostNectar: trip.CostNectar, CostPollen: trip.CostPollen,
			MortalityNectar: mort.Nectar, MortalityPollen: mort.Pollen,
			NectarVisits: vis.Nectar, PollenVisits: vis.Pollen,
			DanceCircuits: dance.Circuits,
		}
		if math.IsInf(p.EnergyEfficiency, 0) || math.IsNaN(p.EnergyEfficiency) {
			p.EnergyEfficiency = 0
		}
		det.Patches[i] = p
		d.PatchNectar[i] = float32(p.Nectar)
		d.PatchPollen[i] = float32(p.Pollen)
		d.NectarVisits += p.NectarVisits
		d.PollenVisits += p.PollenVisits
	}
	d.Detail = det
	return d
}
