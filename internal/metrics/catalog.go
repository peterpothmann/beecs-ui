// Package metrics defines the quantities that plots can show, read from recorded days.
package metrics

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/peterpothmann/beecs-ui/internal/sim"
)

// Metric is a quantity with one value per day, or one value per element (e.g. per patch) and day.
type Metric struct {
	Key   string
	Label string // legend label; for vectors, the prefix of the element labels
	Unit  string
	Doc   string

	Value  func(d *sim.Day) float64   // scalar metric
	Values func(d *sim.Day) []float32 // vector metric, one series per element
}

// IsVector reports whether the metric has one series per element.
func (m *Metric) IsVector() bool { return m.Values != nil }

// Table is a quantity with a table per day, e.g. the age structure. It needs the day's detail.
type Table struct {
	Key    string
	Header []string // column names, the first one is the x column
	Doc    string
	Rows   func(d *sim.Day) [][]float64 // nil if the day has no detail
}

func kgHoney(d *sim.Day, kJ float64) float64 {
	if d.Stores.Honey == 0 {
		return 0
	}
	return kJ * d.HoneyKg / d.Stores.Honey
}

var metricList = []Metric{
	{Key: "Workers.Eggs", Label: "Eggs", Unit: "count", Doc: "Worker eggs", Value: func(d *sim.Day) float64 { return float64(d.Pop.WorkerEggs) }},
	{Key: "Workers.Larvae", Label: "Larvae", Unit: "count", Doc: "Worker larvae", Value: func(d *sim.Day) float64 { return float64(d.Pop.WorkerLarvae) }},
	{Key: "Workers.Pupae", Label: "Pupae", Unit: "count", Doc: "Worker pupae", Value: func(d *sim.Day) float64 { return float64(d.Pop.WorkerPupae) }},
	{Key: "Workers.InHive", Label: "InHive", Unit: "count", Doc: "In-hive workers", Value: func(d *sim.Day) float64 { return float64(d.Pop.WorkersInHive) }},
	{Key: "Workers.Foragers", Label: "Foragers", Unit: "count", Doc: "Foragers", Value: func(d *sim.Day) float64 { return float64(d.Pop.WorkersForagers) }},
	{Key: "Drones.Eggs", Label: "Drone eggs", Unit: "count", Value: func(d *sim.Day) float64 { return float64(d.Pop.DroneEggs) }},
	{Key: "Drones.Larvae", Label: "Drone larvae", Unit: "count", Value: func(d *sim.Day) float64 { return float64(d.Pop.DroneLarvae) }},
	{Key: "Drones.Pupae", Label: "Drone pupae", Unit: "count", Value: func(d *sim.Day) float64 { return float64(d.Pop.DronePupae) }},
	{Key: "Drones.InHive", Label: "Drones", Unit: "count", Value: func(d *sim.Day) float64 { return float64(d.Pop.DronesInHive) }},
	{Key: "Colony.Brood", Label: "Brood", Unit: "count", Value: func(d *sim.Day) float64 { return float64(d.Pop.TotalBrood) }},
	{Key: "Colony.Adults", Label: "Adults", Unit: "count", Value: func(d *sim.Day) float64 { return float64(d.Pop.TotalAdults) }},
	{Key: "Colony.Population", Label: "Population", Unit: "count", Value: func(d *sim.Day) float64 { return float64(d.Pop.TotalPopulation) }},

	{Key: "Stores.Honey", Label: "Honey", Unit: "kg", Value: func(d *sim.Day) float64 { return d.HoneyKg }},
	{Key: "Stores.Pollen", Label: "Pollen", Unit: "kg", Value: func(d *sim.Day) float64 { return d.PollenKg }},
	{Key: "Stores.DecentHoney", Label: "DecentHoney", Unit: "kg", Value: func(d *sim.Day) float64 { return d.DecentHoneyKg }},
	{Key: "Stores.IdealPollen", Label: "IdealPollen", Unit: "kg", Value: func(d *sim.Day) float64 { return d.IdealPollenKg }},
	{Key: "Stores.ProteinFactor", Label: "Protein factor", Unit: "fraction", Doc: "Protein store of nurse bees, as fraction of the maximum", Value: func(d *sim.Day) float64 { return d.Stores.ProteinFactorNurses }},

	{Key: "Colony.AFF", Label: "AFF", Unit: "d", Doc: "Age of first foraging", Value: func(d *sim.Day) float64 { return float64(d.Aff) }},
	{Key: "Foraging.Period", Label: "Foraging period", Unit: "h", Value: func(d *sim.Day) float64 { return d.ForagingHours }},
	{Key: "Foraging.Rounds", Label: "Rounds", Unit: "count", Value: func(d *sim.Day) float64 { return float64(d.Rounds) }},
	{Key: "Foraging.NectarVisits", Label: "Nectar visits", Unit: "count", Value: func(d *sim.Day) float64 { return float64(d.NectarVisits) }},
	{Key: "Foraging.PollenVisits", Label: "Pollen visits", Unit: "count", Value: func(d *sim.Day) float64 { return float64(d.PollenVisits) }},

	{Key: "Flows.EggsLaid", Label: "Eggs laid", Unit: "count/d", Value: func(d *sim.Day) float64 { return float64(d.Flows.Laid[0] + d.Flows.Laid[1]) }},
	{Key: "Flows.Emerged", Label: "Emerged", Unit: "count/d", Value: func(d *sim.Day) float64 { return float64(d.Flows.Emerged[0] + d.Flows.Emerged[1]) }},
	{Key: "Flows.BroodKilled", Label: "Brood killed", Unit: "count/d", Doc: "Brood removed by brood care for lack of nurses or protein", Value: func(d *sim.Day) float64 { return float64(d.Flows.KilledBrood()) }},
	{Key: "Flows.ToForagers", Label: "New foragers", Unit: "count/d", Value: func(d *sim.Day) float64 { return float64(d.Flows.ToForagers) }},
	{Key: "Flows.ForagerDeaths", Label: "Forager deaths", Unit: "count/d", Value: func(d *sim.Day) float64 {
		return float64(d.Flows.ForagersDiedForaging + d.Flows.ForagersDiedOther)
	}},
	{Key: "Flows.HoneyForaging", Label: "Honey foraging (net)", Unit: "kg/d", Value: func(d *sim.Day) float64 { return kgHoney(d, d.Flows.HoneyForaging) }},
	{Key: "Flows.HoneyConsumed", Label: "Honey consumed", Unit: "kg/d", Value: func(d *sim.Day) float64 { return kgHoney(d, d.Flows.HoneyConsumed) }},
	{Key: "Flows.PollenForaging", Label: "Pollen foraging", Unit: "kg/d", Value: func(d *sim.Day) float64 { return d.Flows.PollenForaging * 0.001 }},
	{Key: "Flows.PollenConsumed", Label: "Pollen consumed", Unit: "kg/d", Value: func(d *sim.Day) float64 { return d.Flows.PollenConsumed * 0.001 }},

	{Key: "Patches.Nectar", Label: "Nectar_", Unit: "L", Doc: "Remaining nectar per patch at the end of the day", Values: func(d *sim.Day) []float32 { return d.PatchNectar }},
	{Key: "Patches.Pollen", Label: "Pollen_", Unit: "g", Doc: "Remaining pollen per patch at the end of the day", Values: func(d *sim.Day) []float32 { return d.PatchPollen }},
}

var tableList = []Table{
	{Key: "AgeStructure", Header: []string{"Age", "Eggs", "Larvae", "Pupae", "InHive", "Foragers"},
		Doc: "Worker individuals by age and stage", Rows: ageStructure},
	{Key: "ForagingRounds", Header: []string{"Round", "Lazy", "Resting", "Searching", "Recruited", "Nectar", "Pollen"},
		Doc: "Forager activity at the end of each foraging round of the day", Rows: foragingRounds},
}

var (
	metrics = map[string]*Metric{}
	tables  = map[string]*Table{}
)

func init() {
	for i := range metricList {
		metrics[metricList[i].Key] = &metricList[i]
	}
	for i := range tableList {
		tables[tableList[i].Key] = &tableList[i]
	}
}

// Get returns the metric with the given key.
func Get(key string) (*Metric, error) {
	if m, ok := metrics[key]; ok {
		return m, nil
	}
	return nil, fmt.Errorf("unknown metric '%s', available: %s", key, strings.Join(Keys(), ", "))
}

// GetTable returns the table with the given key.
func GetTable(key string) (*Table, error) {
	if t, ok := tables[key]; ok {
		return t, nil
	}
	keys := make([]string, 0, len(tables))
	for k := range tables {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return nil, fmt.Errorf("unknown table '%s', available: %s", key, strings.Join(keys, ", "))
}

// Keys returns the keys of all metrics.
func Keys() []string {
	keys := make([]string, len(metricList))
	for i := range metricList {
		keys[i] = metricList[i].Key
	}
	return keys
}

// ageStructure has the same layout as beecs' obs.AgeStructure:
// one row per age, NaN where a stage cannot have that age.
func ageStructure(d *sim.Day) [][]float64 {
	det := d.Detail
	if det == nil {
		return nil
	}
	w := sim.Workers
	eggs, larvae, pupae, inHive := det.Eggs[w], det.Larvae[w], det.Pupae[w], det.InHive[w]
	n := len(eggs) + len(larvae) + len(pupae) + len(det.ForagerAges)

	nan := math.NaN()
	rows := make([][]float64, n)
	for i := range rows {
		rows[i] = []float64{float64(i), nan, nan, nan, nan, 0}
	}

	idx := 0
	for _, v := range eggs {
		rows[idx][1] = float64(v)
		idx++
	}
	rows[idx][1] = float64(larvae[0])
	for _, v := range larvae {
		rows[idx][2] = float64(v)
		idx++
	}
	rows[idx][2] = float64(pupae[0])
	for _, v := range pupae {
		rows[idx][3] = float64(v)
		idx++
	}
	rows[idx][3] = float64(inHive[0])

	offset := idx
	aff := min(d.Aff, len(inHive))
	for i := range aff {
		rows[idx][4] = float64(inHive[i])
		idx++
	}
	for i := range offset + aff {
		rows[i][5] = nan
	}
	for age, v := range det.ForagerAges {
		if x := offset + age; x < n && x >= offset+aff {
			rows[x][5] += float64(v)
		}
	}
	if idx < n {
		rows[idx][4] = rows[offset+aff][5]
	}
	return rows
}

func foragingRounds(d *sim.Day) [][]float64 {
	if d.Detail == nil {
		return nil
	}
	rows := make([][]float64, len(d.Detail.Rounds))
	for i, r := range d.Detail.Rounds {
		rows[i] = []float64{float64(i), float64(r.Lazy), float64(r.Resting), float64(r.Searching),
			float64(r.Recruited), float64(r.Nectar), float64(r.Pollen)}
	}
	return rows
}
