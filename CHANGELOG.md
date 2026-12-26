# Changelog

## [Unreleased]

First version of the fork [peterpothmann/beecs-ui](https://github.com/peterpothmann/beecs-ui).

### Features

- The UI is a page in the web browser, in the look of the GO-BumbleBEEHAVE-fast page: map of the hive and the flower patches, tabs Colony, Hive, Patches and Parameters, timeline of the run
- All days of a run are recorded, with the timeline and arrow keys to go back and forward
- Daily flows (eggs laid, deaths, brood killed, new foragers, honey and pollen gain and use) from read-only probes between the model systems
- Parameters tab with the scalar parameters, descriptions, units, presets for weather and flower patches, seed field, loading a parameter file (also by drag-and-drop) and saving
- Indicators of limiting factors in the Hive tab
- Page "How the model works": one day in beecs, process by process, with the numbers of the shown day
- Web version on GitHub Pages: the model compiled to WebAssembly runs in the web browser
- Options `--parameters`, `--seed`, `--days`, `--no-browser`, example scenarios

### Breaking changes

- Module path `github.com/peterpothmann/beecs-ui`
- Ebitengine, the layouts and the observer panels are removed; options `--layout`, `--speed`, `--tab` and `--screenshot` are gone
- Parameter changes restart the run with the same seed

## [[v0.2.2]](https://github.com/mlange-42/beecs-ui/compare/v0.2.1...v0.2.2)

### Other

- Simulation speed settings persist on reset (#27)
- Migrates from Arche to Ark as ECS package (#29)

### Bugfixes

- Fix float slider precision and number display (#28)

## [[v0.2.1]](https://github.com/mlange-42/beecs-ui/compare/v0.2.0...v0.2.1)

### Bugfixes

- Upgrade beecs: fix for proper overwriting of default flower patches when reading from JSON (#26)

## [[v0.2.0]](https://github.com/mlange-42/beecs-ui/compare/v0.1.3...v0.2.0)

### Breaking changes

- Upgrade to beecs v0.4.0, with a renamed parameter (#25)

## [[v0.1.3]](https://github.com/mlange-42/beecs-ui/compare/v0.1.2...v0.1.3)

### Other

- Upgrade to beecs v0.3.0 (#24)

## [[v0.1.2]](https://github.com/mlange-42/beecs-ui/compare/v0.1.1...v0.1.2)

### Bugfixes

- Disable cobra mouse trap, which prevented running from Windows Explorer (#22)

## [[v0.1.1]](https://github.com/mlange-42/beecs-ui/compare/v0.1.0...v0.1.1)

### Other

- Reduce size of precompiled binaries using `-ld` build flags (#20)

## [[v0.1.0]](https://github.com/mlange-42/beecs-ui/tree/v0.1.0)

Initial release of beecs-ui.
