package game

import (
	"errors"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mlange-42/beecs/params"
	"github.com/peterpothmann/beecs-ui/internal/sim"
	"github.com/peterpothmann/beecs-ui/internal/ui"
)

// Options are the command line settings.
type Options struct {
	Layout     string // built-in layout name or JSON file
	ParamsFile string // parameter file, "" for defaults
	Seed       int    // random seed, <= 0 draws one
	Speed      int    // index into sim.Speeds

	Screenshot string // save a screenshot to this PNG file after ShotDays days and exit
	ShotDays   int
	Tab        string // tab shown at the start, e.g. "Parameters"
}

// Run opens the window and blocks until it is closed.
func Run(o Options) error {
	p := params.CustomParams{Parameters: params.Default()}
	if o.ParamsFile != "" {
		if err := p.FromJSONFile(o.ParamsFile); err != nil {
			return err
		}
		p.Parameters.WorkingDirectory.Path = filepath.Dir(o.ParamsFile)
	}

	session, err := sim.NewSession([]params.CustomParams{p}, o.Seed, o.Speed)
	if err != nil {
		return err
	}
	session.StepDays(o.ShotDays)

	u, err := ui.New(session, o.Layout, o.Tab)
	if err != nil {
		return err
	}

	ebiten.SetTPS(sim.TPS)
	ebiten.SetVsyncEnabled(true)
	ebiten.SetWindowSize(1280, 800)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("beecs-ui")

	g := &Game{session: session, ui: u, screenshot: o.Screenshot}
	if err := ebiten.RunGame(g); err != nil && !errors.Is(err, errScreenshotDone) {
		return err
	}
	return nil
}
