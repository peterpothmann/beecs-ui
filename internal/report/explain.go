package report

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/mlange-42/beecs/globals"
	"github.com/mlange-42/beecs/params"
	"github.com/peterpothmann/beecs-ui/internal/sim"
)

// sketchKind names the picture of a step on the explain page.
type sketchKind string

const (
	sketchNone   sketchKind = ""
	sketchStages sketchKind = "stages" // the stages before and after the step
	sketchStores sketchKind = "stores" // the honey and pollen stores before and after the step
	sketchRounds sketchKind = "rounds" // the forager activity per foraging round
)

// explainCtx is the data of the shown day for one step.
type explainCtx struct {
	d, prev       *sim.Day
	before, after *sim.State // probes around the step's system, nil without detail
	p             *params.DefaultParams
}

// explainStep is one entry of "A day in beecs". Steps with a system name are beecs systems,
// in the order of model.Default. Sub-steps (empty system) belong to the system before them.
type explainStep struct {
	system string
	title  string
	text   string
	setup  bool // runs once at the start, not daily
	sketch sketchKind
	nums   func(c *explainCtx) []string
}

// kg converts honey energy [kJ] to mass [kg].
func kg(p *params.DefaultParams, kJ float64) float64 { return kJ / (p.EnergyContent.Honey * 1000) }

func both(a [2]int) string { return fmt.Sprintf("%d workers, %d drones", a[0], a[1]) }

var countStep = explainStep{
	system: "CountPopulation", title: "Count the population",
	text:   "Counts the individuals of all stages. The following processes use these numbers.",
	sketch: sketchStages,
	nums: func(c *explainCtx) []string {
		return []string{fmt.Sprintf("brood %d, adults %d", c.d.Pop.TotalBrood, c.d.Pop.TotalAdults)}
	},
}

// explainSteps follow beecs' model.Default. TestExplainStepsMatchModel checks the order.
var explainSteps = []explainStep{
	{system: "InitStore", setup: true, title: "Fill the stores",
		text: "Fills the honey and pollen stores with InitialStores and sets the protein of the nurses to 100%."},
	{system: "InitCohorts", setup: true, title: "Create the cohorts",
		text: "Creates empty cohorts for eggs, larvae, pupae and in-hive bees, one per day of age. The colony starts with foragers only."},
	{system: "InitPopulation", setup: true, title: "Create the foragers",
		text: "Creates InitialPopulation.Count foragers as squadrons of SquadronSize bees, with random age and milage."},
	{system: "InitPatchesList", setup: true, title: "Create the flower patches",
		text: "Creates the flower patches from InitialPatches, each with its distance and resources."},
	{system: "InitForagingPeriod", setup: true, title: "Read the weather",
		text: "Reads the daily foraging hours from the weather files."},

	{system: "CalcAff", title: "Age of first foraging",
		text: "Each condition moves the age at which bees start foraging (AFF): down if pollen is below 50% of ideal, " +
			"protein below 100%, honey below 35 days of consumption (2 days down) or foragers below 30% of in-hive bees, " +
			"up 2 days if brood is above 10% of the nurse capacity. Far from Base, it is pulled back. AFF changes by at most 1 day per day.",
		nums: affNumbers},
	{system: "CalcForagingPeriod", title: "Foraging hours",
		text: "Takes today's foraging hours from the weather data.",
		nums: func(c *explainCtx) []string {
			return []string{fmt.Sprintf("%.1f h of foraging today", c.d.ForagingHours)}
		}},
	{system: "ReplenishPatches", title: "Refill the patches",
		text: "Sets every patch to today's maximum of nectar and pollen and resets its visit counters.",
		nums: func(c *explainCtx) []string {
			var out []string
			if c.d.Detail == nil {
				return nil
			}
			for _, p := range c.d.Detail.Patches {
				out = append(out, fmt.Sprintf("P%d: %s L nectar, %s g pollen", p.ID, fmtNum(p.MaxNectar), fmtNum(p.MaxPollen)))
			}
			return out
		}},
	{system: "MortalityCohorts", title: "Background mortality",
		text: "Eggs, larvae, pupae and in-hive bees die with their daily mortality, drawn at random for each cohort.", sketch: sketchStages,
		nums: func(c *explainCtx) []string {
			f := &c.d.Flows
			return []string{"eggs: " + both(f.DiedEggs), "larvae: " + both(f.DiedLarvae),
				"pupae: " + both(f.DiedPupae), "in-hive: " + both(f.DiedInHive)}
		}},
	{system: "AgeCohorts", title: "Age by one day",
		text: "All cohorts get one day older. The oldest eggs become larvae, the oldest larvae pupae, and the oldest pupae " +
			"emerge. Emerged bees join the in-hive bees later, in New cohorts. Drones beyond their lifespan die.", sketch: sketchStages,
		nums: func(c *explainCtx) []string {
			f := &c.d.Flows
			return []string{"hatched: " + both(f.Hatched), "pupated: " + both(f.Pupated), "emerged: " + both(f.Emerged),
				fmt.Sprintf("drones too old: %d", f.AgedOut[sim.Drones])}
		}},
	{system: "EggLaying", title: "Egg laying",
		text: "The queen lays MaxEggsPerDay times the season factor, limited by what the nurses can care for (EggNursingLimit) " +
			"and by the free brood cells. In the drone season, DroneEggsProportion of them are drone eggs.", sketch: sketchStages,
		nums: func(c *explainCtx) []string {
			out := []string{"laid: " + both(c.d.Flows.Laid)}
			if c.prev != nil {
				seasonal, nurses, _ := eggLaying(c.d.Index, c.prev, c.p)
				out = append(out, fmt.Sprintf("seasonal maximum %.0f", seasonal))
				if !math.IsInf(nurses, 1) {
					out = append(out, fmt.Sprintf("nurse limit %.0f", nurses))
				}
			}
			return out
		}},
	{system: "TransitionForagers", title: "Become foragers",
		text: "In-hive workers at or above the age of first foraging become foragers, in whole squadrons. " +
			"The remaining bees stay in the hive one more day.", sketch: sketchStages,
		nums: func(c *explainCtx) []string {
			return []string{fmt.Sprintf("%d workers become foragers at AFF %d d", c.d.Flows.ToForagers, c.d.Aff)}
		}},
	countStep,
	{system: "BroodCare", title: "Brood care",
		text: "Brood that exceeds the nurse capacity dies, and larvae starve in proportion to the missing protein of the nurses. " +
			"Drone brood dies first. Without enough nurses, eggs and pupae can die too.", sketch: sketchStages,
		nums: func(c *explainCtx) []string {
			f := &c.d.Flows
			out := []string{fmt.Sprintf("killed: %d (eggs %d, larvae %d, pupae %d)", f.KilledBrood(),
				f.KilledEggs[0]+f.KilledEggs[1], f.KilledLarvae[0]+f.KilledLarvae[1], f.KilledPupae[0]+f.KilledPupae[1])}
			if c.prev != nil {
				out = append(out, fmt.Sprintf("nurse protein used: %.0f%%", 100*c.prev.Stores.ProteinFactorNurses))
			}
			return out
		}},
	{system: "NewCohorts", title: "New cohorts",
		text: "The bees that emerged today join the youngest in-hive cohort.", sketch: sketchStages,
		nums: func(c *explainCtx) []string { return []string{"joined: " + both(c.d.Flows.Emerged)} }},
	countStep,
	{system: "Foraging", title: "Foraging",
		text: "Foraging runs in rounds until today's foraging hours are used up, or not at all with full stores. " +
			"New foragers join first. Each round has the following steps.", sketch: sketchRounds,
		nums: func(c *explainCtx) []string {
			f := &c.d.Flows
			return []string{fmt.Sprintf("%d rounds, %d nectar and %d pollen visits", c.d.Rounds, c.d.NectarVisits, c.d.PollenVisits),
				fmt.Sprintf("honey store %+.3f kg (gain minus flight cost)", kg(c.p, f.HoneyForaging)),
				fmt.Sprintf("pollen store %+.1f g", f.PollenForaging),
				fmt.Sprintf("%d foragers died on trips", f.ForagersDiedForaging)}
		}},
	{title: "Update the patches",
		text: "For each patch: handling time (longer when depleted), trip duration and energy cost, mortality per trip, " +
			"energy efficiency of nectar and the dance circuits it is worth.",
		nums: patchNumbers},
	{title: "Decisions",
		text: "Resting foragers start with a probability set by the stores (ProbBase, ProbHigh, ProbEmergency) and choose pollen " +
			"more often when pollen is short. Active foragers stop with StopProbability. Poor nectar patches are abandoned.",
		sketch: sketchRounds, nums: roundNumbers},
	{title: "Searching",
		text: "Searching foragers find a patch with the patches' detection probabilities. Recruited foragers look for the danced " +
			"patch and find it with FindProbability.", sketch: sketchRounds, nums: roundNumbers},
	{title: "Collecting",
		text: "Experienced foragers fly to their known patch and take a load if enough is left. Each load is taken from the patch.",
		nums: visitNumbers},
	{title: "Flight cost",
		text: "Flying costs energy, taken from the honey store. The round lasts as long as the mean trip of the active foragers."},
	{title: "Mortality on trips",
		text: "Foragers on a trip die with the mortality per trip of their patch.",
		nums: func(c *explainCtx) []string {
			return []string{fmt.Sprintf("%d foragers died on trips today", c.d.Flows.ForagersDiedForaging)}
		}},
	{title: "Dancing",
		text: "Returning nectar foragers dance, resting foragers follow and switch to the danced patch if it is better than theirs. " +
			"Returning pollen foragers recruit PollenDanceFollowers.", sketch: sketchRounds, nums: patchNumbers},
	{title: "Unloading",
		text: "Nectar goes to the honey store, up to its maximum, and pollen to the pollen store.",
		nums: func(c *explainCtx) []string {
			return []string{fmt.Sprintf("pollen gained: %.1f g", c.d.Flows.PollenForaging)}
		}},
	{system: "MortalityForagers", title: "Forager mortality",
		text:   "Foragers die when they reach their maximum lifespan, exceed their lifetime milage, or with the daily mortality of adults.",
		sketch: sketchStages,
		nums: func(c *explainCtx) []string {
			return []string{fmt.Sprintf("%d foragers died", c.d.Flows.ForagersDiedOther)}
		}},
	countStep,
	{system: "HoneyConsumption", title: "Honey consumption",
		text: "Adults, larvae and the warming of the brood use honey.", sketch: sketchStores,
		nums: func(c *explainCtx) []string {
			return []string{fmt.Sprintf("used %.3f kg (%.0f mg)", kg(c.p, c.d.Flows.HoneyConsumed), c.d.HoneyConsumption)}
		}},
	{system: "PollenConsumption", title: "Pollen consumption",
		text: "Adults and larvae use pollen. The ideal pollen store follows the consumption. While pollen is left, the protein " +
			"of the nurses recovers by 1/ProteinStoreNurse per day; without pollen it drops with the brood load.", sketch: sketchStores,
		nums: func(c *explainCtx) []string {
			out := []string{fmt.Sprintf("used %.1f g, ideal store now %.0f g", c.d.Flows.PollenConsumed, 1000*c.d.IdealPollenKg)}
			if c.prev != nil {
				out = append(out, fmt.Sprintf("nurse protein %.0f%% -> %.0f%%", 100*c.prev.Stores.ProteinFactorNurses, 100*c.d.Stores.ProteinFactorNurses))
			}
			return out
		}},
	{system: "FixedTermination", title: "End of the day",
		text: "Ends the run after MaxTicks days or on extinction. The UI runs without a day limit."},
}

func affNumbers(c *explainCtx) []string {
	if c.prev == nil {
		return nil
	}
	pr, s, pop := c.prev, &c.prev.Stores, &c.prev.Pop
	honeyTH := 35 * (pr.HoneyConsumption / 1000) * c.p.EnergyContent.Honey
	n := &c.p.Nursing
	capacity := (float64(pop.WorkersInHive) + float64(pop.WorkersForagers)*n.ForagerNursingContribution) * n.MaxBroodNurseRatio
	yes := func(b bool) string {
		if b {
			return "yes"
		}
		return "no"
	}
	ratio := math.Inf(1)
	if pop.WorkersInHive > 0 {
		ratio = float64(pop.WorkersForagers) / float64(pop.WorkersInHive)
	}
	brood := 0.0
	if capacity > 0 {
		brood = float64(pop.TotalBrood) / capacity
	}
	return []string{
		fmt.Sprintf("AFF %d -> %d d", pr.Aff, c.d.Aff),
		fmt.Sprintf("pollen %.0f%% of ideal < 50%%: %s", 100*s.Pollen/s.IdealPollen, yes(s.Pollen/s.IdealPollen < 0.5)),
		fmt.Sprintf("protein %.0f%% < 100%%: %s", 100*s.ProteinFactorNurses, yes(s.ProteinFactorNurses < 1)),
		fmt.Sprintf("honey %.2f kg < 35 days (%.2f kg): %s", pr.HoneyKg, kg(c.p, honeyTH), yes(s.Honey < honeyTH)),
		fmt.Sprintf("foragers / in-hive %.2f < 0.3: %s", ratio, yes(ratio < 0.3)),
		fmt.Sprintf("brood / nurse capacity %.2f > 0.1: %s", brood, yes(brood > 0.1)),
	}
}

func patchNumbers(c *explainCtx) []string {
	if c.d.Detail == nil {
		return nil
	}
	var out []string
	for _, p := range c.d.Detail.Patches {
		out = append(out, fmt.Sprintf("P%d at %s: trip %.0f s, death %.2f%%, efficiency %s, dance %.0f",
			p.ID, metresText(p.Dist), p.TripNectar, 100*p.MortalityNectar, fmtNum(p.EnergyEfficiency), p.DanceCircuits))
	}
	return out
}

func visitNumbers(c *explainCtx) []string {
	if c.d.Detail == nil {
		return nil
	}
	var out []string
	for _, p := range c.d.Detail.Patches {
		out = append(out, fmt.Sprintf("P%d: %d nectar and %d pollen visits, %s L nectar left",
			p.ID, p.NectarVisits, p.PollenVisits, fmtNum(p.Nectar)))
	}
	return out
}

func roundNumbers(c *explainCtx) []string {
	if c.d.Detail == nil || len(c.d.Detail.Rounds) == 0 {
		return []string{"no foraging rounds today"}
	}
	r := c.d.Detail.Rounds
	first, last := r[0], r[len(r)-1]
	row := func(name string, x globals.ForagingRound) string {
		return fmt.Sprintf("%s: %d resting, %d searching, %d recruited, %d nectar, %d pollen",
			name, x.Resting, x.Searching, x.Recruited, x.Nectar, x.Pollen)
	}
	return []string{
		row("after round 1", first),
		row(fmt.Sprintf("after round %d", len(r)), last),
	}
}

// Step is one step of "A day in beecs" with the numbers of a day.
type Step struct {
	System string     `json:"system"` // name of the beecs system, empty for a step within foraging
	Title  string     `json:"title"`
	Text   string     `json:"text"`
	Setup  bool       `json:"setup"`  // runs once at the start, not daily
	Sketch string     `json:"sketch"` // "stages", "stores", "rounds" or empty
	Lines  []string   `json:"lines"`  // the numbers of the day
	Before *sim.State `json:"before"` // the state before the system of the step, nil without detail
	After  *sim.State `json:"after"`  // the state after it
}

// systemIndex returns the index of the system of each step in Run.StepNames. Steps within foraging get the index of
// Foraging.
func systemIndex() []int {
	out := make([]int, len(explainSteps))
	sys := -1
	for i, s := range explainSteps {
		if s.system != "" {
			sys++
		}
		out[i] = sys
	}
	return out
}

// Explain returns the steps of "A day in beecs" with the numbers of day of h. Day 0 has no numbers.
func Explain(h *sim.History, day int, p *params.DefaultParams) []Step {
	d := h.Day(day)
	c := &explainCtx{d: d, prev: h.Day(day - 1), p: p}
	index := systemIndex()
	out := make([]Step, len(explainSteps))
	for i, s := range explainSteps {
		step := Step{System: s.system, Title: s.title, Text: s.text, Setup: s.setup, Sketch: string(s.sketch),
			Lines: []string{}}
		if d != nil && day > 0 && !s.setup {
			c.before, c.after = nil, nil
			if d.Detail != nil && len(d.Detail.Probes) > index[i]+1 {
				c.before, c.after = &d.Detail.Probes[index[i]], &d.Detail.Probes[index[i]+1]
				step.Before, step.After = c.before, c.after
			}
			if s.nums != nil {
				step.Lines = append(step.Lines, s.nums(c)...)
			}
		}
		out[i] = step
	}
	return out
}

// fmtNum writes v with 3 significant digits, or as a whole number from 100 on.
func fmtNum(v float64) string {
	switch a := math.Abs(v); {
	case a == 0:
		return "0"
	case a >= 100:
		return fmt.Sprintf("%.0f", v)
	case a >= 1:
		return strconv.FormatFloat(v, 'f', 2, 64)
	default:
		return strconv.FormatFloat(v, 'g', 3, 64)
	}
}

// metresText writes a distance, e.g. "500 m" or "1.5 km".
func metresText(m float64) string {
	if m >= 1000 {
		return strings.TrimSuffix(fmt.Sprintf("%.1f", m/1000), ".0") + " km"
	}
	return fmt.Sprintf("%.0f m", m)
}
