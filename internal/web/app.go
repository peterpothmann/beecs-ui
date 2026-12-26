// Package web shows a beecs run as a page in the web browser.
//
// App answers the requests of the page. Show serves the page and the answers on 127.0.0.1.
package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/mlange-42/beecs/params"
	"github.com/peterpothmann/beecs-ui/data"
	"github.com/peterpothmann/beecs-ui/internal/metrics"
	"github.com/peterpothmann/beecs-ui/internal/paramedit"
	"github.com/peterpothmann/beecs-ui/internal/report"
	"github.com/peterpothmann/beecs-ui/internal/sim"
)

const (
	// DefaultTitle is the title of a run with the default parameters.
	DefaultTitle = "default parameters"
	// maxStepDays is the largest number of days of one step request.
	maxStepDays = 365
	// stepBudget is the longest time a step request simulates, so that the page stays responsive.
	stepBudget = 250 * time.Millisecond
)

// Error is an error with the HTTP status of its answer.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

func badRequest(format string, args ...any) error {
	return &Error{Status: http.StatusBadRequest, Message: fmt.Sprintf(format, args...)}
}

func notFound(format string, args ...any) error {
	return &Error{Status: http.StatusNotFound, Message: fmt.Sprintf(format, args...)}
}

// App holds the run and answers the requests of the page, one at a time.
type App struct {
	mu        sync.Mutex
	run       *sim.Run
	title     string // where the parameters come from
	meta      *paramedit.MetaFile
	fields    []paramedit.Field
	patches   []paramedit.PatchPreset
	scalars   []*metrics.Metric // the metrics of DaysAnswer.Rows
	workDir   string            // folder of the parameter file, for files that a loaded file names
	explained bool
}

// NewApp creates the answers for run. title names its parameters, e.g. by their file.
func NewApp(run *sim.Run, title string) (*App, error) {
	meta, err := paramedit.ParseMeta(data.ParamsMeta)
	if err != nil {
		return nil, err
	}
	patches, err := paramedit.LoadPatchPresets(data.Scenarios, "scenarios/patches")
	if err != nil {
		return nil, err
	}
	a := &App{run: run, title: title, meta: meta, fields: meta.Fields(), patches: patches,
		workDir: run.Params.Parameters.WorkingDirectory.Path, explained: true}
	for _, key := range metrics.Keys() {
		if m, _ := metrics.Get(key); !m.IsVector() {
			a.scalars = append(a.scalars, m)
		}
	}
	return a, nil
}

// Answer answers a request of the page: method, path from /api/ on, the query and the body. The result is encoded as
// JSON. An error is an *Error, which tells the HTTP status.
//
//	GET  /api/run                the run so far (RunAnswer)
//	POST /api/step?days=N&have=H simulates up to N days and returns the days after the first H (DaysAnswer)
//	GET  /api/day?day=D          a day with all details (DayAnswer)
//	GET  /api/explain?day=D      "A day in beecs" with the numbers of the day (ExplainAnswer)
//	GET  /api/params             the parameters and their documentation (ParamsAnswer)
//	POST /api/apply              restarts the run with the parameters in the body (RunParams), as /api/run
//	POST /api/load?name=FILE     restarts the run with a parameter file (body), as /api/run
//	POST /api/export             the parameters in the body (RunParams) as a file (ExportAnswer)
func (a *App) Answer(method, path string, query url.Values, body []byte) (any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch method + " " + path {
	case "GET /api/run":
		return a.state(), nil
	case "POST /api/step":
		return a.step(query)
	case "GET /api/day":
		return a.day(query)
	case "GET /api/explain":
		return a.explain(query)
	case "GET /api/params":
		return a.params(), nil
	case "POST /api/apply":
		return a.apply(body)
	case "POST /api/load":
		return a.load(query, body)
	case "POST /api/export":
		return a.export(body)
	}
	return nil, notFound("no answer to %s %s", method, path)
}

// state returns the run with all its days.
func (a *App) state() RunAnswer {
	out := RunAnswer{Program: "beecs-ui", Seed: a.run.Seed(), Title: a.title, Explained: a.explained, Days: a.days(0)}
	for _, m := range a.scalars {
		out.Metrics = append(out.Metrics, MetricInfo{Key: m.Key, Label: m.Label, Unit: m.Unit, Doc: m.Doc})
	}
	return out
}

// days returns the days of the run from have on.
func (a *App) days(have int) DaysAnswer {
	h := a.run.History()
	from := min(have, h.Len())
	out := DaysAnswer{From: from, Rows: [][]float64{}, Nectar: [][]float64{}, Pollen: [][]float64{},
		Finished: a.run.Finished()}
	if err := a.run.Err(); err != nil {
		out.Error = err.Error()
	}
	for _, day := range h.Days()[from:] {
		row := make([]float64, len(a.scalars))
		for j, m := range a.scalars {
			row[j] = finite(m.Value(&day))
		}
		out.Rows = append(out.Rows, row)
		out.Nectar = append(out.Nectar, floats(day.PatchNectar))
		out.Pollen = append(out.Pollen, floats(day.PatchPollen))
	}
	return out
}

func floats(v []float32) []float64 {
	out := make([]float64, len(v))
	for i, x := range v {
		out[i] = finite(float64(x))
	}
	return out
}

func intParam(query url.Values, name string) (int, error) {
	v, err := strconv.Atoi(query.Get(name))
	if err != nil {
		return 0, badRequest("%s must be a whole number", name)
	}
	return v, nil
}

func (a *App) step(query url.Values) (any, error) {
	days, err := intParam(query, "days")
	if err != nil || days < 0 || days > maxStepDays {
		return nil, badRequest("days must be a number from 0 to %d", maxStepDays)
	}
	have, err := intParam(query, "have")
	if err != nil || have < 0 {
		return nil, badRequest("have must be the number of days of the page")
	}
	a.run.StepDays(days, stepBudget)
	return a.days(have), nil
}

// knownDay returns the day of the query, which the run must have.
func (a *App) knownDay(query url.Values) (int, error) {
	day, err := intParam(query, "day")
	if err != nil {
		return 0, err
	}
	if a.run.History().Day(day) == nil {
		return 0, notFound("the run has not simulated day %d", day)
	}
	return day, nil
}

func (a *App) day(query url.Values) (any, error) {
	day, err := a.knownDay(query)
	if err != nil {
		return nil, err
	}
	return dayAnswer(a.run, day), nil
}

// dayAnswer returns day of run r with all details. The run must have the day.
func dayAnswer(r *sim.Run, day int) DayAnswer {
	h := r.History()
	d := h.Day(day)
	p := &r.Params.Parameters
	pop := &d.Pop
	out := DayAnswer{
		Day: day, HasDetail: d.Detail != nil,
		Population: Population{
			WorkerEggs: pop.WorkerEggs, WorkerLarvae: pop.WorkerLarvae, WorkerPupae: pop.WorkerPupae,
			WorkersInHive: pop.WorkersInHive, Foragers: pop.WorkersForagers,
			DroneEggs: pop.DroneEggs, DroneLarvae: pop.DroneLarvae, DronePupae: pop.DronePupae,
			DronesInHive: pop.DronesInHive, TotalBrood: pop.TotalBrood, TotalAdults: pop.TotalAdults,
			TotalPopulation: pop.TotalPopulation,
		},
		Stores: Stores{
			Honey: finite(d.HoneyKg), DecentHoney: finite(d.DecentHoneyKg), MaxHoney: p.Stores.MaxHoneyStoreKg,
			Pollen: finite(d.PollenKg), IdealPollen: finite(d.IdealPollenKg), Protein: finite(d.Stores.ProteinFactorNurses),
		},
		Aff: d.Aff, Hours: finite(d.ForagingHours), Flows: newFlows(d),
		Limits:  report.Limits(d, h.Day(day-1), p),
		Patches: []Patch{}, Rounds: []Round{},
	}
	if det := d.Detail; det != nil {
		for i := range det.Patches {
			out.Patches = append(out.Patches, newPatch(&det.Patches[i]))
		}
		for _, r := range det.Rounds {
			out.Rounds = append(out.Rounds, Round{Lazy: r.Lazy, Resting: r.Resting, Searching: r.Searching,
				Recruited: r.Recruited, Nectar: r.Nectar, Pollen: r.Pollen})
		}
		w := sim.Workers
		out.Cohorts = Cohorts{Eggs: det.Eggs[w], Larvae: det.Larvae[w], Pupae: det.Pupae[w], InHive: det.InHive[w],
			Foragers: det.ForagerAges}
	}
	return out
}

func (a *App) explain(query url.Values) (any, error) {
	day, err := a.knownDay(query)
	if err != nil {
		return nil, err
	}
	r := a.run
	p := &r.Params.Parameters
	return ExplainAnswer{Day: day, Days: r.History().Latest(),
		HoneyKgPerKJ: 1 / (p.EnergyContent.Honey * 1000), Numbers: dayAnswer(r, day),
		Steps: report.Explain(r.History(), day, p)}, nil
}

// ParamsAnswer holds the parameters of the run and their documentation.
type ParamsAnswer struct {
	Fields  []FieldInfo       `json:"fields"`
	Groups  map[string]string `json:"groups"`  // documentation by group
	Weather []string          `json:"weather"` // names of the weather presets
	Patches []string          `json:"patches"` // names of the flower patch presets
	Run     RunParams         `json:"run"`
}

// FieldInfo describes an editable parameter.
type FieldInfo struct {
	Path     string  `json:"path"`  // e.g. "Foragers.FlightVelocity"
	Group    string  `json:"group"` // e.g. "Foragers"
	Name     string  `json:"name"`  // e.g. "FlightVelocity"
	Kind     string  `json:"kind"`  // "float", "int" or "bool"
	Doc      string  `json:"doc"`
	Unit     string  `json:"unit"`
	Min      float64 `json:"min"`
	Max      float64 `json:"max"`
	HasRange bool    `json:"hasRange"`
	Advanced bool    `json:"advanced"`
}

// RunParams are the parameters of a run.
type RunParams struct {
	Seed    int            `json:"seed"`
	Values  map[string]any `json:"values"`  // by FieldInfo.Path
	Weather int            `json:"weather"` // index in ParamsAnswer.Weather, -1 for the weather of the run
	Patches int            `json:"patches"` // index in ParamsAnswer.Patches, -1 for the patches of the run
}

// ExportAnswer is a parameter file.
type ExportAnswer struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

func (a *App) params() ParamsAnswer {
	out := ParamsAnswer{Groups: map[string]string{}, Run: a.runParams()}
	for _, f := range a.fields {
		kind := "float"
		switch {
		case f.IsInt():
			kind = "int"
		case f.IsBool():
			kind = "bool"
		}
		out.Fields = append(out.Fields, FieldInfo{Path: f.Path, Group: f.Group, Name: f.Name, Kind: kind, Doc: f.Doc,
			Unit: f.Unit, Min: f.Min, Max: f.Max, HasRange: f.HasRange, Advanced: f.Advanced})
		if _, ok := out.Groups[f.Group]; !ok {
			out.Groups[f.Group] = a.meta.GroupDoc(f.Group)
		}
	}
	for _, w := range a.meta.Weather {
		out.Weather = append(out.Weather, w.Name)
	}
	for _, p := range a.patches {
		out.Patches = append(out.Patches, p.Name)
	}
	return out
}

func (a *App) runParams() RunParams {
	p := &a.run.Params.Parameters
	rp := RunParams{Seed: a.run.Seed(), Values: map[string]any{},
		Weather: paramedit.MatchWeather(a.meta.Weather, p), Patches: paramedit.MatchPatches(a.patches, p)}
	for _, f := range a.fields {
		if v, err := paramedit.Get(p, f.Path); err == nil {
			rp.Values[f.Path] = v
		}
	}
	return rp
}

// build returns the parameters of the run changed by the RunParams in body.
func (a *App) build(body []byte) (params.CustomParams, error) {
	p := paramedit.Clone(a.run.Params)
	var rp RunParams
	if err := json.Unmarshal(body, &rp); err != nil {
		return p, badRequest("parameters: %v", err)
	}
	if rp.Seed < 1 {
		return p, badRequest("the seed must be 1 or more")
	}
	p.Parameters.RandomSeed.Seed = rp.Seed
	for _, f := range a.fields {
		v, ok := rp.Values[f.Path]
		if !ok {
			continue
		}
		if err := paramedit.Set(&p.Parameters, f.Path, v); err != nil {
			return p, badRequest("%v", err)
		}
	}
	if rp.Weather >= 0 && rp.Weather < len(a.meta.Weather) {
		paramedit.ApplyWeather(&p.Parameters, &a.meta.Weather[rp.Weather])
	}
	if rp.Patches >= 0 && rp.Patches < len(a.patches) {
		paramedit.ApplyPatches(&p.Parameters, &a.patches[rp.Patches])
	}
	return p, nil
}

func (a *App) apply(body []byte) (any, error) {
	p, err := a.build(body)
	if err != nil {
		return nil, err
	}
	return a.restart(p, a.title)
}

// restart replaces the run by a new one with p, whose seed is in RandomSeed. On error, the run goes on.
func (a *App) restart(p params.CustomParams, title string) (any, error) {
	run, err := sim.NewRun(p, p.Parameters.RandomSeed.Seed)
	if err != nil {
		return nil, badRequest("%v", err)
	}
	a.run, a.title = run, title
	return a.state(), nil
}

func (a *App) load(query url.Values, body []byte) (any, error) {
	name := filepath.Base(query.Get("name"))
	p := params.CustomParams{Parameters: params.Default()}
	if err := p.FromJSON(body); err != nil {
		return nil, badRequest("%s: %v", name, err)
	}
	p.Parameters.WorkingDirectory.Path = a.workDir
	if err := sim.Validate(&p.Parameters); err != nil {
		return nil, badRequest("%s: %v (files that it names are read relative to %s; use -p to load it)",
			name, err, a.workDir)
	}
	if p.Parameters.RandomSeed.Seed <= 0 {
		p.Parameters.RandomSeed.Seed = a.run.Seed()
	}
	return a.restart(p, name)
}

func (a *App) export(body []byte) (any, error) {
	p, err := a.build(body)
	if err != nil {
		return nil, err
	}
	text, err := p.ToJSON()
	if err != nil {
		return nil, err
	}
	return ExportAnswer{Name: fmt.Sprintf("beecs-params-%d.json", p.Parameters.RandomSeed.Seed), Text: string(text)}, nil
}

// status returns the HTTP status of err.
func status(err error) int {
	var e *Error
	if errors.As(err, &e) {
		return e.Status
	}
	return http.StatusInternalServerError
}
