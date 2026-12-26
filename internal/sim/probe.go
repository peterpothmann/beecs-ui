package sim

import "github.com/mlange-42/ark/ecs"

// Index of workers and drones in the [2]int arrays of State and Flows.
const (
	Workers = 0
	Drones  = 1
)

// State is the colony state a probe reads between two model systems.
type State struct {
	Eggs   [2]int `json:"eggs"` // individuals per stage, workers and drones
	Larvae [2]int `json:"larvae"`
	Pupae  [2]int `json:"pupae"`
	InHive [2]int `json:"inHive"`

	EggsLast   [2]int `json:"-"` // oldest cohort of each stage
	LarvaeLast [2]int `json:"-"`
	PupaeLast  [2]int `json:"-"`
	InHiveLast [2]int `json:"-"`

	Foragers    int    `json:"foragers"`    // forager individuals
	NewForagers int    `json:"newForagers"` // individuals waiting to become forager squadrons
	NewInHive   [2]int `json:"newInHive"`   // emerged adults waiting to be added to the in-hive cohorts

	Honey  float64 `json:"honey"`  // honey store [kJ]
	Pollen float64 `json:"pollen"` // pollen store [g]

	Aff int `json:"aff"` // age of first foraging [d]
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
