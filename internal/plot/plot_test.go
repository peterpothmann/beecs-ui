package plot

import (
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/mlange-42/beecs/params"
	"github.com/peterpothmann/beecs-ui/internal/sim"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/vgimg"
)

func TestWindow(t *testing.T) {
	cases := []struct{ shown, latest, rows, start, end int }{
		{100, 100, 0, 0, 100},
		{100, 100, 730, 0, 100},
		{1000, 1000, 730, 270, 1000},
		{500, 1000, 730, 270, 1000},
		{100, 2000, 730, 0, 465},
	}
	for _, c := range cases {
		s, e := window(c.shown, c.latest, c.rows)
		if s != c.start || e != c.end {
			t.Errorf("window(%d, %d, %d) = %d, %d, want %d, %d", c.shown, c.latest, c.rows, s, e, c.start, c.end)
		}
	}
}

// Drawing must work for both runs, a shown day with and without detail, and save an image for inspection
// if BEECS_UI_PLOT_DIR is set.
func TestDraw(t *testing.T) {
	a, err := sim.NewRun(params.CustomParams{Parameters: params.Default()}, 3)
	if err != nil {
		t.Fatal(err)
	}
	pb := params.CustomParams{Parameters: params.Default()}
	pb.Parameters.Nursing.MaxEggsPerDay = 1000
	b, err := sim.NewRun(pb, 3)
	if err != nil {
		t.Fatal(err)
	}
	for range 200 {
		a.Step()
		b.Step()
	}

	ts, err := Decode("TimeSeries", []byte(`{"Labels": {"Title": "Cohorts"}, "Series": ["Workers.Eggs", {"Metric": "Stores.Pollen", "Scale": 20}, "Patches.Nectar"], "Stacked": true}`))
	if err != nil {
		t.Fatal(err)
	}
	ln, err := Decode("Lines", []byte(`{"Labels": {"Title": "Age"}, "Table": "AgeStructure"}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode("TimeSeries", []byte(`{"Series": ["NoSuchMetric"]}`)); err == nil {
		t.Fatal("expected error for unknown metric")
	}

	ctx := &Context{Runs: []*sim.History{a.History(), b.History()}, Shown: 120, Latest: 200}
	for name, d := range map[string]Drawer{"timeseries": ts, "lines": ln} {
		canvas := vgimg.New(vg.Points(500), vg.Points(300))
		d.Draw(ctx, canvas)
		if dir := os.Getenv("BEECS_UI_PLOT_DIR"); dir != "" {
			f, err := os.Create(dir + "/" + name + ".png")
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, canvas.Image().(*image.RGBA)); err != nil {
				t.Fatal(err)
			}
			f.Close()
		}
	}
}
