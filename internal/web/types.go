package web

import (
	"math"

	"github.com/peterpothmann/beecs-ui/internal/report"
	"github.com/peterpothmann/beecs-ui/internal/sim"
)

// RunAnswer is everything a page needs when it is opened, and after the run was restarted.
type RunAnswer struct {
	Program string       `json:"program"`
	Seed    int          `json:"seed"`
	Title   string       `json:"title"`   // where the parameters come from, e.g. a file name
	Metrics []MetricInfo `json:"metrics"` // the columns of DaysAnswer.Rows
	// Explained: there is a page that explains the model at explain/.
	Explained bool `json:"explained"`
	// Days holds the days of the run so far.
	Days DaysAnswer `json:"days"`
}

// MetricInfo describes a quantity with one value per day.
type MetricInfo struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Unit  string `json:"unit"`
	Doc   string `json:"doc,omitempty"`
}

// DaysAnswer holds the days of the run from the day From on.
type DaysAnswer struct {
	From     int         `json:"from"`
	Rows     [][]float64 `json:"rows"`   // one row per day, one value per metric of RunAnswer.Metrics
	Nectar   [][]float64 `json:"nectar"` // nectar left per patch at the end of each day [L]
	Pollen   [][]float64 `json:"pollen"` // pollen left per patch at the end of each day [g]
	Finished bool        `json:"finished"`
	Error    string      `json:"error,omitempty"`
}

// DayAnswer is one day of a run with all details.
type DayAnswer struct {
	Day       int  `json:"day"`
	HasDetail bool `json:"hasDetail"` // false for days older than sim.DetailDays

	Population Population `json:"population"`
	Stores     Stores     `json:"stores"`
	Aff        int        `json:"aff"`           // age of first foraging [d]
	Hours      float64    `json:"foragingHours"` // [h]
	Flows      Flows      `json:"flows"`

	Limits  []report.Indicator `json:"limits"`
	Patches []Patch            `json:"patches"`
	Rounds  []Round            `json:"rounds"`
	Cohorts Cohorts            `json:"cohorts"`
}

// Population counts the bees by stage.
type Population struct {
	WorkerEggs      int `json:"workerEggs"`
	WorkerLarvae    int `json:"workerLarvae"`
	WorkerPupae     int `json:"workerPupae"`
	WorkersInHive   int `json:"workersInHive"`
	Foragers        int `json:"foragers"`
	DroneEggs       int `json:"droneEggs"`
	DroneLarvae     int `json:"droneLarvae"`
	DronePupae      int `json:"dronePupae"`
	DronesInHive    int `json:"dronesInHive"`
	TotalBrood      int `json:"totalBrood"`
	TotalAdults     int `json:"totalAdults"`
	TotalPopulation int `json:"totalPopulation"`
}

// Stores are the stores of the colony.
type Stores struct {
	Honey       float64 `json:"honey"`       // [kg]
	DecentHoney float64 `json:"decentHoney"` // [kg]
	MaxHoney    float64 `json:"maxHoney"`    // [kg]
	Pollen      float64 `json:"pollen"`      // [kg]
	IdealPollen float64 `json:"idealPollen"` // [kg]
	Protein     float64 `json:"protein"`     // protein of the nurses, fraction of the maximum
}

// Flows are the transitions of the day. Pairs are workers and drones.
type Flows struct {
	Laid       [2]int `json:"laid"`
	DiedEggs   [2]int `json:"diedEggs"` // background mortality
	DiedLarvae [2]int `json:"diedLarvae"`
	DiedPupae  [2]int `json:"diedPupae"`
	DiedInHive [2]int `json:"diedInHive"`
	Hatched    [2]int `json:"hatched"`
	Pupated    [2]int `json:"pupated"`
	Emerged    [2]int `json:"emerged"`
	AgedOut    [2]int `json:"agedOut"`

	KilledEggs   [2]int `json:"killedEggs"` // brood care
	KilledLarvae [2]int `json:"killedLarvae"`
	KilledPupae  [2]int `json:"killedPupae"`

	ToForagers           int `json:"toForagers"`
	ForagersDiedForaging int `json:"foragersDiedForaging"`
	ForagersDiedOther    int `json:"foragersDiedOther"`

	HoneyForaging  float64 `json:"honeyForaging"`  // net, gain minus flight cost [kg]
	HoneyConsumed  float64 `json:"honeyConsumed"`  // [kg]
	PollenForaging float64 `json:"pollenForaging"` // [g]
	PollenConsumed float64 `json:"pollenConsumed"` // [g]
}

// Patch is a flower patch at the end of the day.
type Patch struct {
	X    float64 `json:"x"` // relative to the hive [m]
	Y    float64 `json:"y"`
	Dist float64 `json:"dist"` // [m]

	Nectar    float64 `json:"nectar"`    // left [L]
	MaxNectar float64 `json:"maxNectar"` // in the morning [L]
	Pollen    float64 `json:"pollen"`    // left [g]
	MaxPollen float64 `json:"maxPollen"` // [g]

	Concentration float64 `json:"concentration"` // sucrose [mol/L]
	Detection     float64 `json:"detection"`     // probability to find the patch
	Efficiency    float64 `json:"efficiency"`    // energy efficiency of nectar foraging

	HandlingNectar  float64 `json:"handlingNectar"` // [s]
	HandlingPollen  float64 `json:"handlingPollen"`
	TripNectar      float64 `json:"tripNectar"` // [s]
	TripPollen      float64 `json:"tripPollen"`
	CostNectar      float64 `json:"costNectar"` // [kJ]
	CostPollen      float64 `json:"costPollen"`
	MortalityNectar float64 `json:"mortalityNectar"` // per trip
	MortalityPollen float64 `json:"mortalityPollen"`

	NectarVisits int     `json:"nectarVisits"`
	PollenVisits int     `json:"pollenVisits"`
	Dance        float64 `json:"dance"` // dance circuits
}

// Round is the forager activity at the end of a foraging round, in squadrons.
type Round struct {
	Lazy      int `json:"lazy"`
	Resting   int `json:"resting"`
	Searching int `json:"searching"`
	Recruited int `json:"recruited"`
	Nectar    int `json:"nectar"`
	Pollen    int `json:"pollen"`
}

// Cohorts are the workers by age, one entry per day of age in each stage.
type Cohorts struct {
	Eggs     []int `json:"eggs"`
	Larvae   []int `json:"larvae"`
	Pupae    []int `json:"pupae"`
	InHive   []int `json:"inHive"`
	Foragers []int `json:"foragers"` // by age since emerging [d]
}

// ExplainAnswer is "A day in beecs" with the numbers of a day.
type ExplainAnswer struct {
	Day  int `json:"day"`
	Days int `json:"days"` // the latest day of the run

	HoneyKgPerKJ float64       `json:"honeyKgPerKJ"` // converts the honey of report.Step states [kJ] to mass
	Numbers      DayAnswer     `json:"numbers"`      // the day with all details
	Steps        []report.Step `json:"steps"`
}

// finite returns v, rounded to 4 decimals, or 0 if it is not finite. JSON has no NaN and infinity.
func finite(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*1e4) / 1e4
}

// honeyKg converts an amount of honey energy [kJ] of day d to mass [kg].
func honeyKg(d *sim.Day, kJ float64) float64 {
	if d.Stores.Honey == 0 {
		return 0
	}
	return kJ * d.HoneyKg / d.Stores.Honey
}

func newPatch(p *sim.Patch) Patch {
	return Patch{
		X: finite(p.X), Y: finite(p.Y), Dist: finite(p.Dist),
		Nectar: finite(p.Nectar), MaxNectar: finite(p.MaxNectar), Pollen: finite(p.Pollen), MaxPollen: finite(p.MaxPollen),
		Concentration: finite(p.NectarConcentration), Detection: finite(p.DetectionProbability),
		Efficiency:     finite(p.EnergyEfficiency),
		HandlingNectar: finite(p.HandlingNectar), HandlingPollen: finite(p.HandlingPollen),
		TripNectar: finite(p.TripNectar), TripPollen: finite(p.TripPollen),
		CostNectar: finite(p.CostNectar), CostPollen: finite(p.CostPollen),
		MortalityNectar: finite(p.MortalityNectar), MortalityPollen: finite(p.MortalityPollen),
		NectarVisits: p.NectarVisits, PollenVisits: p.PollenVisits, Dance: finite(p.DanceCircuits),
	}
}

func newFlows(d *sim.Day) Flows {
	f := &d.Flows
	return Flows{
		Laid: f.Laid, DiedEggs: f.DiedEggs, DiedLarvae: f.DiedLarvae, DiedPupae: f.DiedPupae, DiedInHive: f.DiedInHive,
		Hatched: f.Hatched, Pupated: f.Pupated, Emerged: f.Emerged, AgedOut: f.AgedOut,
		KilledEggs: f.KilledEggs, KilledLarvae: f.KilledLarvae, KilledPupae: f.KilledPupae,
		ToForagers: f.ToForagers, ForagersDiedForaging: f.ForagersDiedForaging, ForagersDiedOther: f.ForagersDiedOther,
		HoneyForaging: finite(honeyKg(d, f.HoneyForaging)), HoneyConsumed: finite(honeyKg(d, f.HoneyConsumed)),
		PollenForaging: finite(f.PollenForaging), PollenConsumed: finite(f.PollenConsumed),
	}
}
