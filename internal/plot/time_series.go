package plot

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"

	"github.com/peterpothmann/beecs-ui/internal/metrics"
	"github.com/peterpothmann/beecs-ui/internal/sim"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg/vgimg"
)

// Series selects a metric for a time series plot.
// In JSON, it is either a metric key or an object.
type Series struct {
	Metric string  // metric key, see package metrics
	Scale  float64 // factor applied to the values. Optional, default 1.
	Label  string  // legend label. Optional, defaults to the metric's label.

	metric *metrics.Metric
}

// UnmarshalJSON accepts a plain metric key or an object.
func (s *Series) UnmarshalJSON(data []byte) error {
	var key string
	if err := json.Unmarshal(data, &key); err == nil {
		*s = Series{Metric: key}
		return nil
	}
	type plain Series
	return json.Unmarshal(data, (*plain)(s))
}

// TimeSeries plots metrics over days.
type TimeSeries struct {
	Labels  Labels     // labels for plot and axes. Optional.
	Series  []Series   // metrics to plot.
	Stacked bool       // plot cumulative sums of the series. Optional.
	MaxRows int        // number of days shown. Zero means all. Optional.
	YLim    [2]float64 // y axis limits. Optional, default auto.
}

// Init resolves the metrics.
func (t *TimeSeries) Init() error {
	if len(t.Series) == 0 {
		return fmt.Errorf("no series given")
	}
	for i := range t.Series {
		s := &t.Series[i]
		m, err := metrics.Get(s.Metric)
		if err != nil {
			return err
		}
		s.metric = m
		if s.Scale == 0 {
			s.Scale = 1
		}
		if s.Label == "" {
			s.Label = m.Label
			if s.Scale != 1 {
				s.Label += " x" + strconv.FormatFloat(s.Scale, 'f', -1, 64)
			}
		}
	}
	return nil
}

// window returns the days shown: the latest maxRows days,
// or a window around the shown day if it is further back.
func window(shown, latest, maxRows int) (int, int) {
	if maxRows <= 0 {
		return 0, latest
	}
	end := latest
	if shown < latest-maxRows {
		end = min(latest, shown+maxRows/2)
	}
	return max(0, end-maxRows), end
}

type labeledLine struct {
	label string
	xys   plotter.XYs
}

func (t *TimeSeries) collect(h *sim.History, start, end int) []labeledLine {
	days := h.Days()
	end = min(end, len(days)-1)
	if start > end {
		return nil
	}
	days = days[start : end+1]

	var lines []labeledLine
	for _, s := range t.Series {
		if !s.metric.IsVector() {
			xys := make(plotter.XYs, len(days))
			for i := range days {
				xys[i] = plotter.XY{X: float64(days[i].Index), Y: s.metric.Value(&days[i]) * s.Scale}
			}
			lines = append(lines, labeledLine{s.Label, xys})
			continue
		}
		n := len(s.metric.Values(&days[len(days)-1]))
		for k := range n {
			xys := make(plotter.XYs, 0, len(days))
			for i := range days {
				v := s.metric.Values(&days[i])
				if k < len(v) {
					xys = append(xys, plotter.XY{X: float64(days[i].Index), Y: float64(v[k]) * s.Scale})
				}
			}
			lines = append(lines, labeledLine{fmt.Sprintf("%s%d", s.Label, k), xys})
		}
	}

	if t.Stacked {
		for i := 1; i < len(lines); i++ {
			if len(lines[i].xys) != len(lines[i-1].xys) {
				continue
			}
			for j := range lines[i].xys {
				lines[i].xys[j].Y += lines[i-1].xys[j].Y
			}
			lines[i].label = "+" + lines[i].label
		}
	}
	return lines
}

// Draw the plot.
func (t *TimeSeries) Draw(ctx *Context, canvas *vgimg.Canvas) {
	p := newPlot(t.Labels)
	start, end := window(ctx.Shown, ctx.Latest, t.MaxRows)
	p.X.Min, p.X.Max = float64(start), float64(max(end, start+1))

	for ri, h := range ctx.Runs {
		for li, l := range t.collect(h, start, end) {
			if len(l.xys) == 0 {
				continue
			}
			line, err := plotter.NewLine(l.xys)
			if err != nil {
				continue
			}
			line.Color = defaultColors[li%len(defaultColors)]
			line.Dashes = runDashes(ri)
			p.Add(line)
			if ri == 0 {
				p.Legend.Add(l.label, line)
			}
		}
	}

	if t.YLim[0] != 0 || t.YLim[1] != 0 {
		p.Y.Min, p.Y.Max = t.YLim[0], t.YLim[1]
	}
	if ctx.Shown < ctx.Latest && !math.IsInf(p.Y.Min, 0) && !math.IsInf(p.Y.Max, 0) {
		addCursor(p, float64(ctx.Shown))
	}
	drawPlot(p, canvas)
}
