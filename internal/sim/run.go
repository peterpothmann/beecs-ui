package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"github.com/mlange-42/ark-tools/app"
	"github.com/mlange-42/beecs/model"
	"github.com/mlange-42/beecs/params"
)

// Run is one model run with its recorded history.
type Run struct {
	Params    params.CustomParams // parameters of the run, with the seed in RandomSeed
	StepNames []string            // names of the model systems, in the order of DayDetail.Probes

	app      *app.App
	rec      *recorder
	history  History
	finished bool
	err      error
}

// DrawSeed returns a random positive seed.
func DrawSeed() int { return rand.IntN(math.MaxInt32-1) + 1 }

// NewRun builds and initializes a run of the default beecs model with probes between all systems.
// The seed must be positive, so that runs are reproducible.
func NewRun(p params.CustomParams, seed int) (r *Run, err error) {
	if seed <= 0 {
		return nil, fmt.Errorf("seed must be positive, got %d", seed)
	}
	if err := Validate(&p.Parameters); err != nil {
		return nil, err
	}
	defer func() {
		if rec := recover(); rec != nil {
			r, err = nil, fmt.Errorf("model setup failed: %v", rec)
		}
	}()

	p.Parameters.Termination.MaxTicks = 0
	p.Parameters.RandomSeed.Seed = seed

	systems := model.Default(&p, app.New()).Systems.Systems()

	rec := newRecorder(systems)
	withProbes := make([]app.System, 0, 2*len(systems)+1)
	names := make([]string, len(systems))
	for i, s := range systems {
		withProbes = append(withProbes, &probe{rec: rec, index: i}, s)
		names[i] = systemName(s)
	}
	withProbes = append(withProbes, &probe{rec: rec, index: len(systems)})

	a := model.WithSystems(&p, withProbes, nil)
	a.Initialize()
	rec.init(a.World)

	r = &Run{
		Params:    p,
		StepNames: names,
		app:       a,
		rec:       rec,
		history:   newHistory(DetailDays),
	}
	r.history.add(rec.snapshot(0, false))
	return r, nil
}

// Seed returns the random seed of the run.
func (r *Run) Seed() int { return r.Params.Parameters.RandomSeed.Seed }

// History returns the recorded days.
func (r *Run) History() *History { return &r.history }

// Finished reports whether the run ended, by extinction or an error.
func (r *Run) Finished() bool { return r.finished }

// Err returns the error that ended the run, if any.
func (r *Run) Err() error { return r.err }

// StepDays simulates up to days days. It stops when the time budget is used up, so that a page that waits for it stays
// responsive. A budget of 0 has no limit.
func (r *Run) StepDays(days int, budget time.Duration) {
	start := time.Now()
	for range days {
		if r.finished || (budget > 0 && time.Since(start) > budget) {
			return
		}
		r.Step()
	}
}

// Step simulates one day and records it.
func (r *Run) Step() {
	if r.finished {
		return
	}
	defer func() {
		if rec := recover(); rec != nil {
			r.err = fmt.Errorf("day %d: %v", r.history.Latest()+1, rec)
			r.finished = true
		}
	}()
	cont := r.app.Update()
	r.history.add(r.rec.snapshot(r.history.Len(), true))
	if !cont {
		r.finished = true
		r.app.Finalize()
	}
}
