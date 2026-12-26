package sim

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/mlange-42/beecs/params"
)

// Session runs one or more model runs in sync and holds the shown day.
//
// All runs of a session share the seed. The latest day is the one of run A.
type Session struct {
	Clock Clock

	seed    int
	runs    []*Run
	viewing bool // an earlier day is shown
	viewDay int  // the day shown while viewing
	target  int  // fast-forward until this day, -1 if none
	version uint64
}

// DrawSeed returns a random positive seed.
func DrawSeed() int { return rand.IntN(math.MaxInt32-1) + 1 }

// NewSession starts a session with one run per parameter set. A seed <= 0 draws a random seed.
func NewSession(p []params.CustomParams, seed int, speed int) (*Session, error) {
	s := &Session{Clock: NewClock(speed), target: -1}
	if err := s.Restart(p, seed); err != nil {
		return nil, err
	}
	return s, nil
}

// Restart replaces all runs by new runs with the given parameters. A seed <= 0 draws a random seed.
// On error, the previous runs are kept.
func (s *Session) Restart(p []params.CustomParams, seed int) error {
	if seed <= 0 {
		seed = DrawSeed()
	}
	runs := make([]*Run, len(p))
	for i := range p {
		r, err := NewRun(p[i], seed)
		if err != nil {
			return err
		}
		runs[i] = r
	}
	s.seed = seed
	s.runs = runs
	s.viewing = false
	s.target = -1
	s.Clock.Paused = true
	s.Clock.reset()
	s.version++
	return nil
}

// Seed returns the seed shared by all runs.
func (s *Session) Seed() int { return s.seed }

// Runs returns the runs, A first.
func (s *Session) Runs() []*Run { return s.runs }

// Params returns the parameters of all runs.
func (s *Session) Params() []params.CustomParams {
	p := make([]params.CustomParams, len(s.runs))
	for i, r := range s.runs {
		p[i] = r.Params
	}
	return p
}

// Version changes whenever a day is added or the runs are replaced.
func (s *Session) Version() uint64 { return s.version }

// Latest returns the most recent simulated day.
func (s *Session) Latest() int { return s.runs[0].history.Latest() }

// Shown returns the day on screen: an earlier day while viewing, else the latest.
func (s *Session) Shown() int {
	if s.viewing {
		return s.viewDay
	}
	return s.Latest()
}

// Viewing reports whether an earlier day than the latest is shown.
func (s *Session) Viewing() bool { return s.viewing }

// Finished reports whether run A has ended.
func (s *Session) Finished() bool { return s.runs[0].finished }

// FastForwarding reports whether the session runs to a target day.
func (s *Session) FastForwarding() bool { return s.target >= 0 }

// Update advances the session by one frame.
func (s *Session) Update() {
	switch {
	case s.target >= 0:
		s.fastForward()
	case !s.Clock.Paused && !s.Finished():
		s.Advance()
	}
	if s.Finished() && !s.viewing {
		s.Clock.Paused = true
	}
}

// Advance simulates the days that are due in this frame at the selected speed.
// While an earlier day is shown, it goes through the recorded days first.
func (s *Session) Advance() {
	n := s.Clock.due()
	start := time.Now()
	for range n {
		if !s.ViewForward() {
			if s.Finished() || time.Since(start) > frameBudget {
				return
			}
			s.step()
		}
	}
}

// Retreat steps back through the recorded days at the selected speed (← held down).
func (s *Session) Retreat() {
	for range s.Clock.dueBack() {
		s.ViewBack(1)
	}
}

// StepOnce shows the next day, simulating it if needed.
func (s *Session) StepOnce() {
	s.Clock.Paused = true
	s.target = -1
	if !s.ViewForward() {
		s.step()
	}
}

// RunDays fast-forwards by n days from the shown day, as fast as the frame budget allows.
func (s *Session) RunDays(n int) {
	s.Clock.Paused = true
	s.viewing = false
	s.target = s.Latest() + n
}

// TogglePause pauses or resumes the run.
func (s *Session) TogglePause() {
	s.target = -1
	if !s.Finished() || s.viewing {
		s.Clock.Paused = !s.Clock.Paused
	}
}

// ViewBack shows the day n days before the shown one, down to day 0.
func (s *Session) ViewBack(n int) {
	s.target = -1
	d := max(s.Shown()-n, 0)
	s.viewing, s.viewDay = d < s.Latest(), d
}

// ViewForward shows the next recorded day. It reports false if the latest day is shown.
func (s *Session) ViewForward() bool {
	if !s.viewing {
		return false
	}
	s.viewDay++
	if s.viewDay >= s.Latest() {
		s.viewing = false
	}
	return true
}

// ViewDay shows the given day, clamped to the recorded days.
func (s *Session) ViewDay(d int) {
	d = max(0, min(d, s.Latest()))
	s.viewing, s.viewDay = d < s.Latest(), d
}

func (s *Session) fastForward() {
	start := time.Now()
	for s.Latest() < s.target && !s.Finished() {
		if time.Since(start) > frameBudget {
			return
		}
		s.step()
	}
	s.target = -1
}

func (s *Session) step() {
	for _, r := range s.runs {
		r.Step()
	}
	s.version++
}

// StepDays simulates n days at once, e.g. for screenshots.
func (s *Session) StepDays(n int) {
	for range n {
		if s.Finished() {
			return
		}
		s.step()
	}
}
