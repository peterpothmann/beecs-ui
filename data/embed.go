// Package data holds the files that beecs-ui needs besides the model.
package data

import "embed"

// ParamsMeta overlays the documentation of the beecs parameters.
//
//go:embed params/meta.json
var ParamsMeta []byte

// Scenarios holds presets, e.g. flower patches in scenarios/patches.
//
//go:embed scenarios
var Scenarios embed.FS
