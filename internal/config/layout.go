package config

import "github.com/peterpothmann/beecs-ui/internal/plot"

// DefaultDrawInterval is the number of frames between redraws of a plot while the model runs.
const DefaultDrawInterval = 5

type Layout struct {
	Parameters []ParameterSection
	Rows       []LayoutRow
}

type LayoutRow struct {
	Height int
	Panels []LayoutPanel
}

type LayoutPanel struct {
	Drawer       plot.Drawer
	DrawInterval int
}

type layoutJs struct {
	Parameters []ParameterSection
	Rows       []layoutRowJs
}

type layoutRowJs struct {
	Height int
	Panels []layoutPanelJs
}

type layoutPanelJs struct {
	Template     string
	Drawer       string
	Config       entry
	DrawInterval int
}

type entry struct {
	Bytes []byte
}

func (e *entry) UnmarshalJSON(jsonData []byte) error {
	e.Bytes = jsonData
	return nil
}

func (e entry) MarshalJSON() ([]byte, error) {
	return e.Bytes, nil
}
