// Package beecsui starts beecs-ui: a run of beecs, shown as a page in the web browser.
package beecsui

import (
	"os"
	"path/filepath"

	"github.com/mlange-42/beecs/params"
	"github.com/peterpothmann/beecs-ui/internal/sim"
	"github.com/peterpothmann/beecs-ui/internal/web"
)

// Options are the command line settings.
type Options struct {
	ParamsFile string // parameter file, "" for the defaults
	Seed       int    // random seed, <= 0 draws one
	Days       int    // days to simulate before the page opens
	NoBrowser  bool   // print the address only, e.g. on a computer without a display
}

// Run starts the run and shows it in the web browser. It returns when the page or Ctrl+C ends it.
func Run(o Options) error {
	p := params.CustomParams{Parameters: params.Default()}
	title := web.DefaultTitle
	if o.ParamsFile != "" {
		if err := p.FromJSONFile(o.ParamsFile); err != nil {
			return err
		}
		p.Parameters.WorkingDirectory.Path = filepath.Dir(o.ParamsFile)
		title = filepath.Base(o.ParamsFile)
	}
	seed := o.Seed
	if seed <= 0 {
		seed = sim.DrawSeed()
	}
	run, err := sim.NewRun(p, seed)
	if err != nil {
		return err
	}
	run.StepDays(o.Days, 0)

	app, err := web.NewApp(run, title)
	if err != nil {
		return err
	}
	open := web.OpenBrowser
	if o.NoBrowser {
		open = func(string) error { return nil }
	}
	return web.Show(app, web.Config{Log: os.Stdout, Open: open})
}
