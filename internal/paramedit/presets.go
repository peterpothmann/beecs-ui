package paramedit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"reflect"
	"slices"
	"strings"

	"github.com/mlange-42/beecs/comp"
	"github.com/mlange-42/beecs/params"
)

// PatchPreset is a named set of flower patches.
type PatchPreset struct {
	Name    string
	Patches []comp.PatchConfig
}

// LoadPatchPresets reads all JSON files in dir, each an array of patch configurations.
// The preset "default" comes first, the others in alphabetical order.
func LoadPatchPresets(fsys fs.FS, dir string) ([]PatchPreset, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	var presets []PatchPreset
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		content, err := fs.ReadFile(fsys, path.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		var patches []comp.PatchConfig
		dec := json.NewDecoder(bytes.NewReader(content))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&patches); err != nil {
			return nil, fmt.Errorf("patch preset %s: %w", e.Name(), err)
		}
		presets = append(presets, PatchPreset{Name: strings.TrimSuffix(e.Name(), ".json"), Patches: patches})
	}
	slices.SortFunc(presets, func(a, b PatchPreset) int {
		switch {
		case a.Name == "default":
			return -1
		case b.Name == "default":
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return presets, nil
}

// MatchPatches returns the index of the preset equal to the patches of p, or -1.
func MatchPatches(presets []PatchPreset, p *params.DefaultParams) int {
	if p.InitialPatches.File != "" {
		return -1
	}
	for i := range presets {
		if reflect.DeepEqual(presets[i].Patches, p.InitialPatches.Patches) {
			return i
		}
	}
	return -1
}

// ApplyPatches replaces the patches of p by a copy of the preset.
func ApplyPatches(p *params.DefaultParams, preset *PatchPreset) {
	content, _ := json.Marshal(preset.Patches)
	var patches []comp.PatchConfig
	_ = json.Unmarshal(content, &patches)
	p.InitialPatches = params.InitialPatches{Patches: patches}
}

// MatchWeather returns the index of the built-in weather preset used by p, or -1.
func MatchWeather(presets []Preset, p *params.DefaultParams) int {
	fp := &p.ForagingPeriod
	if !fp.Builtin || len(fp.Years) > 0 {
		return -1
	}
	for i := range presets {
		if slices.Equal(presets[i].Files, fp.Files) {
			return i
		}
	}
	return -1
}

// ApplyWeather sets the built-in weather files of the preset.
func ApplyWeather(p *params.DefaultParams, preset *Preset) {
	p.ForagingPeriod.Builtin = true
	p.ForagingPeriod.Years = nil
	p.ForagingPeriod.Files = slices.Clone(preset.Files)
}

// Clone returns a deep copy of p, so that patches and weather files are not shared.
func Clone(p params.CustomParams) params.CustomParams {
	content, err := json.Marshal(p.Parameters)
	if err != nil {
		panic(err)
	}
	c := params.CustomParams{Custom: p.Custom}
	if err := json.Unmarshal(content, &c.Parameters); err != nil {
		panic(err)
	}
	return c
}

// Changed reports whether the field at path differs between a and b.
func Changed(a, b *params.DefaultParams, path string) bool {
	va, err := Get(a, path)
	if err != nil {
		return false
	}
	vb, _ := Get(b, path)
	return va != vb
}

// CountChanged counts the editable fields, the weather and the patches that differ between a and b.
func (m *MetaFile) CountChanged(a, b *params.DefaultParams) int {
	n := 0
	for _, f := range m.Fields() {
		if Changed(a, b, f.Path) {
			n++
		}
	}
	if !reflect.DeepEqual(a.ForagingPeriod, b.ForagingPeriod) {
		n++
	}
	if !reflect.DeepEqual(a.InitialPatches, b.InitialPatches) {
		n++
	}
	return n
}
