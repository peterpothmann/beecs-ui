package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"

	"github.com/peterpothmann/beecs-ui/internal/plot"
)

// FromFile reads a layout. Panels can refer to templates in panelTemplates.
func FromFile(f fs.FS, path string, templatesFS fs.FS, panelTemplates string) (*Layout, error) {
	panels := map[string]layoutPanelJs{}
	if templatesFS != nil {
		content, err := fs.ReadFile(templatesFS, panelTemplates)
		if err != nil {
			return nil, err
		}
		if err := decodeStrict(content, &panels); err != nil {
			return nil, fmt.Errorf("panel templates: %w", err)
		}
	}

	content, err := fs.ReadFile(f, path)
	if err != nil {
		return nil, err
	}
	layoutJs := layoutJs{}
	if err := decodeStrict(content, &layoutJs); err != nil {
		return nil, fmt.Errorf("layout %s: %w", path, err)
	}

	layout := &Layout{}
	for i, row := range layoutJs.Rows {
		layout.Rows = append(layout.Rows, LayoutRow{Height: row.Height})
		for _, panel := range row.Panels {
			if panel.Template != "" {
				replace, ok := panels[panel.Template]
				if !ok {
					return nil, fmt.Errorf("no panel template '%s' found", panel.Template)
				}
				panel = replace
			}

			drawer, err := plot.Decode(panel.Drawer, panel.Config.Bytes)
			if err != nil {
				return nil, err
			}
			interval := panel.DrawInterval
			if interval <= 0 {
				interval = DefaultDrawInterval
			}
			layout.Rows[i].Panels = append(layout.Rows[i].Panels, LayoutPanel{
				Drawer:       drawer,
				DrawInterval: interval,
			})
		}
	}
	return layout, nil
}

func decodeStrict(content []byte, v any) error {
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	return decoder.Decode(v)
}
