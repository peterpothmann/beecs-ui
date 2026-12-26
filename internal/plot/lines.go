package plot

import (
	"fmt"
	"math"

	"github.com/peterpothmann/beecs-ui/internal/metrics"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg/vgimg"
)

// Lines plots a table of the shown day, one line per column, e.g. the age structure.
type Lines struct {
	Labels  Labels     // labels for plot and axes. Optional.
	Table   string     // table key, see package metrics.
	Columns []string   // y columns. Optional, defaults to all but the first (x) column.
	XLim    [2]float64 // x axis limits. Optional, default auto.
	YLim    [2]float64 // y axis limits. Optional, default auto.

	table   *metrics.Table
	indices []int
}

// Init resolves the table and columns.
func (l *Lines) Init() error {
	t, err := metrics.GetTable(l.Table)
	if err != nil {
		return err
	}
	l.table = t
	if len(l.Columns) == 0 {
		for i := 1; i < len(t.Header); i++ {
			l.indices = append(l.indices, i)
		}
		return nil
	}
	for _, c := range l.Columns {
		i, ok := find(t.Header, c)
		if !ok {
			return fmt.Errorf("table %s has no column '%s'", l.Table, c)
		}
		l.indices = append(l.indices, i)
	}
	return nil
}

// Draw the plot.
func (l *Lines) Draw(ctx *Context, canvas *vgimg.Canvas) {
	labels := l.Labels
	labels.Title = fmt.Sprintf("%s, day %d", labels.Title, ctx.Shown)
	missing := false

	p := newPlot(labels)
	for ri, h := range ctx.Runs {
		day := h.Day(ctx.Shown)
		if day == nil {
			continue
		}
		rows := l.table.Rows(day)
		if rows == nil {
			missing = true
			continue
		}
		for li, col := range l.indices {
			xys := make(plotter.XYs, 0, len(rows))
			for _, row := range rows {
				if !math.IsNaN(row[col]) {
					xys = append(xys, plotter.XY{X: row[0], Y: row[col]})
				}
			}
			if len(xys) == 0 {
				continue
			}
			line, err := plotter.NewLine(xys)
			if err != nil {
				continue
			}
			line.Color = defaultColors[li%len(defaultColors)]
			line.Dashes = runDashes(ri)
			p.Add(line)
			if ri == 0 {
				p.Legend.Add(l.table.Header[col], line)
			}
		}
	}
	if missing {
		p.Title.Text += " (detail not kept)"
	}

	if l.XLim[0] != 0 || l.XLim[1] != 0 {
		p.X.Min, p.X.Max = l.XLim[0], l.XLim[1]
	}
	if l.YLim[0] != 0 || l.YLim[1] != 0 {
		p.Y.Min, p.Y.Max = l.YLim[0], l.YLim[1]
	}
	drawPlot(p, canvas)
}
