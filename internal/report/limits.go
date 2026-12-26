// Package report rates and explains a recorded day of beecs: the factors that limit the colony and the
// processes of the day with their numbers.
package report

import (
	"fmt"
	"math"

	"github.com/mlange-42/beecs/params"
	"github.com/mlange-42/beecs/util"
	"github.com/peterpothmann/beecs-ui/internal/sim"
)

// Level of an indicator.
type Level string

const (
	LevelOK   Level = "ok"
	LevelWarn Level = "warn"
	LevelBad  Level = "bad"
)

// Indicator rates one factor that may limit the colony on a day.
type Indicator struct {
	Name  string  `json:"name"`
	Level Level   `json:"level"`
	Text  string  `json:"text"`
	Value float64 `json:"-"` // the rated quantity, e.g. the brood per nurse capacity, can be +Inf
}

// nurseCapacity is the brood the nurses can care for, as in beecs' BroodCare and EggLaying.
func nurseCapacity(pop *sim.Day, n *params.Nursing) float64 {
	return (float64(pop.Pop.WorkersInHive) + float64(pop.Pop.WorkersForagers)*n.ForagerNursingContribution) * n.MaxBroodNurseRatio
}

// eggLaying computes the eggs of a day as beecs' EggLaying does, from the population of the day before.
// It returns the seasonal maximum, the nurse limit (+Inf without limit) and the eggs.
func eggLaying(day int, prev *sim.Day, p *params.DefaultParams) (seasonal, nurses float64, eggs int) {
	n := &p.Nursing
	seasonal = float64(n.MaxEggsPerDay) * util.Season(int64(day-1))
	nurses = math.Inf(1)
	elr := seasonal
	if n.EggNursingLimit {
		dev := &p.WorkerDevelopment
		nurses = nurseCapacity(prev, n) / float64(dev.EggTime+dev.LarvaeTime+dev.PupaeTime)
		elr = math.Min(elr, nurses)
	}
	elr = math.Min(elr, float64(n.MaxEggsPerDay))
	eggs = int(math.Round(elr))
	if prev.Pop.TotalBrood+eggs > n.MaxBroodCells {
		eggs = n.MaxBroodCells - prev.Pop.TotalBrood
	}
	return seasonal, nurses, eggs
}

// Limits rates the factors that limit the colony on day d. prev is the day before, nil on day 0.
func Limits(d, prev *sim.Day, p *params.DefaultParams) []Indicator {
	var out []Indicator

	if prev != nil {
		seasonal, nurses, eggs := eggLaying(d.Index, prev, p)
		ind := Indicator{Name: "Egg laying", Value: float64(eggs)}
		laid := d.Flows.Laid[sim.Workers] + d.Flows.Laid[sim.Drones]
		switch {
		case nurses < seasonal:
			ind.Level = LevelWarn
			ind.Text = fmt.Sprintf("%d eggs, limited by nurses to %.0f (season allows %.0f)", laid, nurses, seasonal)
		default:
			ind.Text = fmt.Sprintf("%d eggs, the seasonal maximum of %.0f", laid, seasonal)
		}
		out = append(out, ind)
	}

	capacity := nurseCapacity(d, &p.Nursing)
	load := math.Inf(1)
	if capacity > 0 {
		load = float64(d.Pop.TotalBrood) / capacity
	} else if d.Pop.TotalBrood == 0 {
		load = 0
	}
	nurse := Indicator{Name: "Nurses", Value: load,
		Text: fmt.Sprintf("brood is %.0f%% of what the nurses can care for (%d of %.0f)", 100*load, d.Pop.TotalBrood, capacity)}
	switch {
	case load > 1:
		nurse.Level = LevelBad
	case load > 0.9:
		nurse.Level = LevelWarn
	}
	out = append(out, nurse)

	s := &d.Stores
	pollen := Indicator{Name: "Pollen", Value: s.Pollen / s.IdealPollen}
	switch {
	case s.Pollen <= 0:
		pollen.Level, pollen.Text = LevelBad, "store empty: the protein of the nurses drops"
	case pollen.Value < 0.2:
		pollen.Level, pollen.Text = LevelWarn, fmt.Sprintf("%.0f%% of ideal, below 20%%: high foraging probability", 100*pollen.Value)
	default:
		pollen.Text = fmt.Sprintf("%.0f%% of ideal", 100*pollen.Value)
	}
	out = append(out, pollen)

	// Brood care runs before pollen consumption, so it uses the protein of the day before.
	careProtein := s.ProteinFactorNurses
	if prev != nil {
		careProtein = prev.Stores.ProteinFactorNurses
	}
	protein := Indicator{Name: "Protein", Value: careProtein,
		Text: fmt.Sprintf("nurses had %.0f%% protein at brood care (%.0f%% at the end of the day)",
			100*careProtein, 100*s.ProteinFactorNurses)}
	if careProtein < 1 {
		protein.Level = LevelBad
		protein.Text = fmt.Sprintf("nurses had %.0f%% protein: %.0f%% of the larvae starved (%.0f%% at the end of the day)",
			100*careProtein, 100*(1-careProtein), 100*s.ProteinFactorNurses)
	}
	out = append(out, protein)

	honey := Indicator{Name: "Honey", Value: s.Honey / s.DecentHoney}
	switch {
	case honey.Value < 0.2:
		honey.Level, honey.Text = LevelBad, fmt.Sprintf("%.0f%% of decent, below 20%%: emergency foraging", 100*honey.Value)
	case honey.Value < 0.5:
		honey.Level, honey.Text = LevelWarn, fmt.Sprintf("%.0f%% of decent, below 50%%: high foraging probability", 100*honey.Value)
	default:
		honey.Text = fmt.Sprintf("%.0f%% of decent", 100*honey.Value)
	}
	out = append(out, honey)

	if d.Index > 0 {
		weather := Indicator{Name: "Weather", Value: d.ForagingHours}
		maxHoney := p.Stores.MaxHoneyStoreKg * 1000 * p.EnergyContent.Honey
		switch {
		case d.ForagingHours <= 0:
			weather.Level, weather.Text = LevelWarn, "no foraging: no flight weather today"
		case d.Rounds == 0 && s.Honey >= 0.95*maxHoney && s.Pollen >= s.IdealPollen:
			weather.Text = "no foraging needed: stores are full"
		default:
			weather.Text = fmt.Sprintf("%.1f h of foraging, %d rounds", d.ForagingHours, d.Rounds)
		}
		out = append(out, weather)

		killed := d.Flows.KilledBrood()
		brood := Indicator{Name: "Brood care", Value: float64(killed), Text: "no brood killed today"}
		if killed > 0 {
			cause := "lack of nurses"
			if careProtein < 1 {
				cause = "lack of protein, maybe also of nurses"
			}
			brood.Level, brood.Text = LevelBad, fmt.Sprintf("%d brood killed today for %s", killed, cause)
		}
		out = append(out, brood)
	}
	return out
}
