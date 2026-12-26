package data

import "embed"

//go:embed fonts
var Fonts embed.FS

//go:embed images
var Images embed.FS

//go:embed layouts
var Layouts embed.FS

// ParamsMeta overlays the documentation of the beecs parameters.
//
//go:embed params/meta.json
var ParamsMeta []byte

// Scenarios holds presets, e.g. flower patches in scenarios/patches.
//
//go:embed scenarios
var Scenarios embed.FS
