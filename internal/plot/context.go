package plot

import (
	"encoding/json"
	"fmt"
	"image/color"

	"github.com/peterpothmann/beecs-ui/internal/sim"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
	"gonum.org/v1/plot/vg/vgimg"
)

// Context is what drawers read: the histories of all runs and the shown day.
type Context struct {
	Runs   []*sim.History // run A first, then B if present
	Shown  int            // the day on screen
	Latest int            // the most recent day
}

// Drawer draws a plot from the recorded history.
type Drawer interface {
	// Init checks the configuration and resolves metric names.
	Init() error
	// Draw draws the plot onto the canvas.
	Draw(ctx *Context, canvas *vgimg.Canvas)
}

var drawers = map[string]func() Drawer{
	"TimeSeries": func() Drawer { return &TimeSeries{} },
	"Lines":      func() Drawer { return &Lines{} },
}

// Decode creates a drawer of the named type from its JSON configuration.
func Decode(name string, config []byte) (Drawer, error) {
	newDrawer, ok := drawers[name]
	if !ok {
		return nil, fmt.Errorf("unknown drawer type '%s', available: TimeSeries, Lines", name)
	}
	d := newDrawer()
	if len(config) > 0 {
		if err := json.Unmarshal(config, d); err != nil {
			return nil, fmt.Errorf("drawer %s: %w", name, err)
		}
	}
	if err := d.Init(); err != nil {
		return nil, fmt.Errorf("drawer %s: %w", name, err)
	}
	return d, nil
}

var cursorColor = color.RGBA{200, 30, 30, 255}

// runDashes returns the line dashes of run i: A solid, B dashed.
func runDashes(i int) []vg.Length {
	if i == 0 {
		return nil
	}
	return []vg.Length{vg.Points(5), vg.Points(3)}
}

// addCursor draws a vertical line at x over the current y range of the plot.
func addCursor(p *plot.Plot, x float64) {
	line, err := plotter.NewLine(plotter.XYs{{X: x, Y: p.Y.Min}, {X: x, Y: p.Y.Max}})
	if err != nil {
		return
	}
	line.Color = cursorColor
	line.Width = vg.Points(1)
	p.Add(line)
}

// newPlot creates a plot with the common styling.
func newPlot(l Labels) *plot.Plot {
	p := plot.New()
	setLabels(p, l)
	p.X.Tick.Marker = removeLastTicks{}
	p.Legend = plot.NewLegend()
	p.Legend.TextStyle.Font.Variant = "Mono"
	return p
}

func drawPlot(p *plot.Plot, canvas *vgimg.Canvas) {
	p.Draw(draw.New(canvas))
}
