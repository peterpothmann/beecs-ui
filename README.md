# beecs-ui

[![Test status](https://img.shields.io/github/actions/workflow/status/peterpothmann/beecs-ui/tests.yml?branch=main&label=Tests&logo=github)](https://github.com/peterpothmann/beecs-ui/actions/workflows/tests.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/peterpothmann/beecs-ui)](https://goreportcard.com/report/github.com/peterpothmann/beecs-ui)
[![Go Reference](https://img.shields.io/badge/reference-%23007D9C?logo=go&logoColor=white&labelColor=gray)](https://pkg.go.dev/github.com/peterpothmann/beecs-ui)
[![GitHub](https://img.shields.io/badge/github-repo-blue?logo=github)](https://github.com/peterpothmann/beecs-ui)

Graphical user interface for the [beecs](https://github.com/mlange-42/beecs) honeybee model,
a Go implementation of BEEHAVE. It is a fork of [mlange-42/beecs-ui](https://github.com/mlange-42/beecs-ui)
and runs as a page in the web browser.

**Try it online:** https://peterpothmann.github.io/beecs-ui/

![Colony tab](docs/screenshots/colony.png)

## Features

* Map of the hive and the flower patches, with the foraging of each day
* Charts of the colony, and the factors that limit it on each day
* Going back to any day of the run
* Editing parameters, weather and flower patches, loading and saving parameter files
* *How the model works*: one day of the run, process by process

![How the model works](docs/screenshots/explain.png)

## Installation

Install with [Go](https://go.dev):

```
go install github.com/peterpothmann/beecs-ui@main
```

## Usage

```
beecs-ui [options]
```

| Option | Meaning |
|--------|---------|
| `-p, --parameters FILE` | parameter file |
| `--seed N` | random seed, 0 draws one |
| `--days N` | days to simulate before the page opens |
| `--no-browser` | print the address of the page instead of opening it |

Parameter files are beecs JSON files, see [examples](examples). Values not in the file keep the beecs defaults.
The web version cannot read other files that a parameter file names.

Keys: Space runs or pauses, Left and Right go through the days, Up and Down change the speed.

## Development

```
go test ./...
go generate ./internal/paramedit/   # parameter descriptions, after upgrading beecs
```

The page is plain HTML, CSS and JavaScript in [internal/web/static](internal/web/static), without a build step.
[internal/web/wasm](internal/web/wasm) is the WebAssembly version for the web site.
