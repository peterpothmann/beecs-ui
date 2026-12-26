package sim

import "time"

// TPS is the fixed update rate of the UI.
const TPS = 60

// Speeds are the selectable simulation speeds in days per second.
var Speeds = []float64{0.5, 1, 2, 5, 10, 20, 50, 100, 365, 1000}

// frameBudget limits the simulation time per frame, so the UI stays responsive at high speeds.
const frameBudget = 12 * time.Millisecond

// Clock converts the selected speed into simulated days per frame.
type Clock struct {
	Speed  int // index into Speeds
	Paused bool

	pending     float64 // fraction of a day not yet simulated
	backPending float64 // fraction of a day not yet stepped back
}

// NewClock returns a paused clock with the given speed index.
func NewClock(speed int) Clock {
	return Clock{Speed: clampSpeed(speed), Paused: true}
}

// DaysPerSecond returns the selected speed.
func (c *Clock) DaysPerSecond() float64 { return Speeds[c.Speed] }

func (c *Clock) Faster() { c.Speed = clampSpeed(c.Speed + 1) }
func (c *Clock) Slower() { c.Speed = clampSpeed(c.Speed - 1) }

func clampSpeed(i int) int { return max(0, min(i, len(Speeds)-1)) }

// due adds one frame and returns the whole days that are due.
func (c *Clock) due() int {
	c.pending += Speeds[c.Speed] / TPS
	n := int(c.pending)
	c.pending -= float64(n)
	return n
}

// dueBack adds one frame of stepping back and returns the whole days that are due.
func (c *Clock) dueBack() int {
	c.backPending += Speeds[c.Speed] / TPS
	n := int(c.backPending)
	c.backPending -= float64(n)
	return n
}

func (c *Clock) reset() {
	c.pending = 0
	c.backPending = 0
}
