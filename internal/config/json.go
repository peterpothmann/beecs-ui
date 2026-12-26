package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"

	"github.com/peterpothmann/beecs-ui/internal/plot"
)

func FromFile(f fs.FS, path string, templatesFS fs.FS, paramTemplates string, panelTemplates string) (*Layout, error) {
	pars, panels, err := readTemplates(templatesFS, paramTemplates, panelTemplates)
	if err != nil {
		return nil, err
	}

	content, err := fs.ReadFile(f, path)
	if err != nil {
		return nil, err
	}

	layoutJs := layoutJs{}
	if err := decodeStrict(content, &layoutJs); err != nil {
		return nil, fmt.Errorf("layout %s: %w", path, err)
	}

	layout := &Layout{
		Parameters: layoutJs.Parameters,
	}

	for i := range layout.Parameters {
		section := &layout.Parameters[i]
		for j := range section.Parameters {
			tpl := section.Parameters[j].Template
			if tpl != "" {
				replace, ok := pars[tpl]
				if !ok {
					return nil, fmt.Errorf("no parameter template '%s' found", tpl)
				}
				section.Parameters[j] = replace
			}
		}
	}

	for i, row := range layoutJs.Rows {
		layout.Rows = append(layout.Rows, LayoutRow{
			Height: row.Height,
		})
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

func readTemplates(f fs.FS, paramTemplates string, panelTemplates string) (map[string]Parameter, map[string]layoutPanelJs, error) {
	pars := map[string]Parameter{}
	panels := map[string]layoutPanelJs{}

	if f == nil {
		return pars, panels, nil
	}

	content, err := fs.ReadFile(f, paramTemplates)
	if err != nil {
		return nil, nil, err
	}
	if err := decodeStrict(content, &pars); err != nil {
		return nil, nil, fmt.Errorf("parameter templates: %w", err)
	}

	content, err = fs.ReadFile(f, panelTemplates)
	if err != nil {
		return nil, nil, err
	}
	if err := decodeStrict(content, &panels); err != nil {
		return nil, nil, fmt.Errorf("panel templates: %w", err)
	}

	return pars, panels, nil
}
