package sim

import (
	"fmt"
	"io/fs"
	"os"
	"path"

	"github.com/mlange-42/beecs/data"
	"github.com/mlange-42/beecs/params"
	"github.com/mlange-42/beecs/util"
)

// Validate reads the files referenced by the parameters as beecs does,
// so that errors are reported instead of ending the program with log.Fatal.
func Validate(p *params.DefaultParams) error {
	wd := p.WorkingDirectory.Path

	if p.InitialPatches.File != "" {
		file := path.Join(wd, p.InitialPatches.File)
		if _, err := util.PatchesFromFile(file); err != nil {
			return fmt.Errorf("patches file '%s': %w", file, err)
		}
	}
	if len(p.InitialPatches.Patches) == 0 && p.InitialPatches.File == "" {
		return fmt.Errorf("no flower patches")
	}
	for i, pc := range p.InitialPatches.Patches {
		n := 0
		for _, set := range []bool{pc.ConstantPatch != nil, pc.SeasonalPatch != nil, pc.ScriptedPatch != nil} {
			if set {
				n++
			}
		}
		if n != 1 {
			return fmt.Errorf("patch %d needs exactly one of ConstantPatch, SeasonalPatch and ScriptedPatch, has %d", i, n)
		}
	}

	fp := &p.ForagingPeriod
	years := 0
	for _, arr := range fp.Years {
		if len(arr)%365 != 0 {
			return fmt.Errorf("foraging period data needs a multiple of 365 values, has %d", len(arr))
		}
		years += len(arr) / 365
	}
	var fsys fs.FS = data.ForagingPeriod
	if !fp.Builtin {
		fsys = os.DirFS(wd)
	}
	for _, f := range fp.Files {
		arr, err := util.FloatArrayFromFile(fsys, f)
		if err != nil {
			return fmt.Errorf("foraging period file '%s': %w", f, err)
		}
		if len(arr)%365 != 0 {
			return fmt.Errorf("foraging period file '%s' needs a multiple of 365 values, has %d", f, len(arr))
		}
		years += len(arr) / 365
	}
	if years == 0 {
		return fmt.Errorf("no foraging period data")
	}

	if p.Foragers.SquadronSize <= 0 {
		return fmt.Errorf("squadron size must be positive")
	}
	if p.AgeFirstForaging.Min < 1 || p.AgeFirstForaging.Min > p.AgeFirstForaging.Base || p.AgeFirstForaging.Base > p.AgeFirstForaging.Max {
		return fmt.Errorf("age of first foraging needs 1 <= Min <= Base <= Max")
	}
	for _, dev := range [][3]int{
		{p.WorkerDevelopment.EggTime, p.WorkerDevelopment.LarvaeTime, p.WorkerDevelopment.PupaeTime},
		{p.DroneDevelopment.EggTime, p.DroneDevelopment.LarvaeTime, p.DroneDevelopment.PupaeTime},
	} {
		if dev[0] < 1 || dev[1] < 1 || dev[2] < 1 {
			return fmt.Errorf("development times must be at least 1 day")
		}
	}
	if p.DroneDevelopment.MaxLifespan < 1 {
		return fmt.Errorf("maximum drone lifespan must be at least 1 day")
	}
	if p.InitialPopulation.MaxAge <= p.InitialPopulation.MinAge {
		return fmt.Errorf("initial population needs MinAge < MaxAge")
	}
	return nil
}
