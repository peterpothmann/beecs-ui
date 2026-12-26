package sim

import (
	"github.com/mlange-42/beecs/globals"
)

// Day is the model state at the end of a simulated day.
//
// Day 0 is the state after initialization, day N the state after N simulated days.
// Scalar fields are kept for all days, Detail only for the most recent days.
type Day struct {
	Index int // number of simulated days

	Pop    globals.PopulationStats
	Stores globals.Stores

	HoneyKg       float64 // honey store [kg]
	DecentHoneyKg float64 // decent honey store [kg]
	PollenKg      float64 // pollen store [kg]
	IdealPollenKg float64 // ideal pollen store [kg]

	Aff              int     // age of first foraging [d]
	ForagingHours    float64 // foraging period of the day [h]
	HoneyConsumption float64 // honey consumption of the day [mg]
	Rounds           int     // foraging rounds of the day
	NectarVisits     int     // nectar visits of all patches
	PollenVisits     int     // pollen visits of all patches

	PatchNectar []float32 // remaining nectar per patch at the end of the day [L]
	PatchPollen []float32 // remaining pollen per patch at the end of the day [g]

	Flows Flows

	Detail *DayDetail // nil if the day is older than the detail buffer
}

// DayDetail holds the large per-day data.
type DayDetail struct {
	Eggs, Larvae, Pupae, InHive [2][]int // cohorts by age, workers and drones

	ForagerAges []int // forager individuals by age [d]

	Rounds  []globals.ForagingRound
	Patches []Patch

	Probes []State // state before each model system and after the last one, see Run.StepNames
}

// Patch is the state of a flower patch at the end of a day.
type Patch struct {
	ID   int     // index in creation order
	X, Y float64 // coordinates relative to the hive [m]
	Dist float64 // distance to the hive [m]

	Nectar, MaxNectar float64 // remaining and daily maximum nectar [L]
	Pollen, MaxPollen float64 // remaining and daily maximum pollen [g]

	NectarConcentration  float64 // [mol/L]
	DetectionProbability float64
	EnergyEfficiency     float64

	HandlingNectar, HandlingPollen   float64 // handling time [s]
	TripNectar, TripPollen           float64 // trip duration [s]
	CostNectar, CostPollen           float64 // trip energy cost [kJ]
	MortalityNectar, MortalityPollen float64 // mortality per trip

	NectarVisits, PollenVisits int
	DanceCircuits              float64
}

// Flows are the daily transitions, derived from the probes around the model systems.
type Flows struct {
	Laid [2]int // eggs laid

	DiedEggs, DiedLarvae, DiedPupae, DiedInHive [2]int // background mortality

	Hatched [2]int // eggs to larvae
	Pupated [2]int // larvae to pupae
	Emerged [2]int // pupae to in-hive adults
	AgedOut [2]int // in-hive adults beyond the maximum age

	KilledEggs, KilledLarvae, KilledPupae [2]int // brood care: lack of nurses or protein

	ToForagers int // in-hive workers that became foragers

	ForagersDiedForaging int // foragers that died during foraging trips
	ForagersDiedOther    int // foragers that died from age, milage or background mortality

	HoneyForaging  float64 // net honey store change by foraging, gain minus flight cost [kJ]
	PollenForaging float64 // pollen gain by foraging [g]
	HoneyConsumed  float64 // honey consumed by the colony [kJ]
	PollenConsumed float64 // pollen consumed by the colony [g]
}

// KilledBrood is the total brood killed by brood care.
func (f *Flows) KilledBrood() int {
	n := 0
	for k := range 2 {
		n += f.KilledEggs[k] + f.KilledLarvae[k] + f.KilledPupae[k]
	}
	return n
}

func sub(a, b [2]int) [2]int { return [2]int{a[0] - b[0], a[1] - b[1]} }

// addFlows adds the flows of one model system to f.
func addFlows(f *Flows, kind stepKind, before, after *State) {
	switch kind {
	case stepMortalityCohorts:
		f.DiedEggs = sub(before.Eggs, after.Eggs)
		f.DiedLarvae = sub(before.Larvae, after.Larvae)
		f.DiedPupae = sub(before.Pupae, after.Pupae)
		f.DiedInHive = sub(before.InHive, after.InHive)
	case stepAgeCohorts:
		f.Hatched = before.EggsLast
		f.Pupated = before.LarvaeLast
		f.Emerged = before.PupaeLast
		f.AgedOut = before.InHiveLast
	case stepEggLaying:
		f.Laid = sub(after.Eggs, before.Eggs)
	case stepTransitionForagers:
		f.ToForagers = after.NewForagers - before.NewForagers
	case stepBroodCare:
		f.KilledEggs = sub(before.Eggs, after.Eggs)
		f.KilledLarvae = sub(before.Larvae, after.Larvae)
		f.KilledPupae = sub(before.Pupae, after.Pupae)
	case stepForaging:
		f.ForagersDiedForaging = before.Foragers + before.NewForagers - after.Foragers - after.NewForagers
		f.HoneyForaging = after.Honey - before.Honey
		f.PollenForaging = after.Pollen - before.Pollen
	case stepMortalityForagers:
		f.ForagersDiedOther = before.Foragers - after.Foragers
	case stepHoneyConsumption:
		f.HoneyConsumed = before.Honey - after.Honey
	case stepPollenConsumption:
		f.PollenConsumed = before.Pollen - after.Pollen
	}
}
