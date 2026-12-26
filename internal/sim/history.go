package sim

// DetailDays is the number of most recent days for which DayDetail is kept.
const DetailDays = 3 * 365

// History holds all days of a run. Detail is dropped for days older than detailDays.
type History struct {
	days       []Day
	detailDays int
}

func newHistory(detailDays int) History {
	return History{detailDays: detailDays}
}

func (h *History) add(d Day) {
	h.days = append(h.days, d)
	if i := len(h.days) - 1 - h.detailDays; i >= 0 {
		h.days[i].Detail = nil
	}
}

// Len returns the number of recorded days, including day 0.
func (h *History) Len() int { return len(h.days) }

// Latest returns the index of the most recent day.
func (h *History) Latest() int { return len(h.days) - 1 }

// Day returns day i, or nil if it is not recorded.
func (h *History) Day(i int) *Day {
	if i < 0 || i >= len(h.days) {
		return nil
	}
	return &h.days[i]
}

// Days returns all recorded days. The slice must not be modified.
func (h *History) Days() []Day { return h.days }
