package sim

import "github.com/mlange-42/ark/ecs"

// Index of workers and drones in the [2]int arrays of State and Flows.
const (
	Workers = 0
	Drones  = 1
)

// State is the colony state a probe reads between two model systems.
type State struct {
	Eggs, Larvae, Pupae, InHive [2]int // individuals per stage, workers and drones

	EggsLast, LarvaeLast, PupaeLast, InHiveLast [2]int // oldest cohort of each stage

	Foragers    int    // forager individuals
	NewForagers int    // individuals waiting to become forager squadrons
	NewInHive   [2]int // emerged adults waiting to be added to the in-hive cohorts

	Honey  float64 // honey store [kJ]
	Pollen float64 // pollen store [g]

	Aff int // age of first foraging [d]
}

// probe is a read-only system placed between two model systems.
// It must not change the world or draw random numbers, so the run stays identical to one without probes.
type probe struct {
	rec   *recorder
	index int
}

func (p *probe) Initialize(w *ecs.World) {}
func (p *probe) Update(w *ecs.World)     { p.rec.capture(p.index) }
func (p *probe) Finalize(w *ecs.World)   {}
