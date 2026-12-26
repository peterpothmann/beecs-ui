package paramedit

//go:generate go run ../gen/paramdocs paramdocs_gen.go

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/mlange-42/beecs/params"
)

// Doc is the documentation of a parameter from the beecs source.
type Doc struct {
	Text string
	Unit string
}

// Meta overlays the generated documentation of a parameter. Empty fields keep the generated values.
type Meta struct {
	Doc      string   // replaces a missing or weak doc comment
	Unit     string   // replaces the unit; "-" for dimensionless values
	Min      *float64 // lower end of the slider
	Max      *float64 // upper end of the slider
	Advanced bool     // shown only with "Show advanced"
	Hidden   bool     // not editable in the parameters tab
}

// Preset is a named choice of files, e.g. a weather series or a set of flower patches.
type Preset struct {
	Name  string
	Files []string
}

// MetaFile is the content of data/params/meta.json.
type MetaFile struct {
	Params  map[string]Meta // by path, e.g. "Foragers.MaxKmPerDay"
	Groups  map[string]string
	Weather []Preset // built-in foraging period files of beecs
}

// ParseMeta reads the overlay file.
func ParseMeta(content []byte) (*MetaFile, error) {
	m := MetaFile{}
	dec := json.NewDecoder(bytes.NewReader(content))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("parameter meta file: %w", err)
	}
	for path := range m.Params {
		if _, err := field(&params.DefaultParams{}, path); err != nil {
			return nil, fmt.Errorf("parameter meta file: %w", err)
		}
	}
	return &m, nil
}

// Field is an editable scalar parameter.
type Field struct {
	Path  string // e.g. "Foragers.FlightVelocity"
	Group string
	Name  string
	Kind  reflect.Kind // Float64, Float32, Int or Bool

	Doc  string
	Unit string

	Min, Max float64
	HasRange bool
	Advanced bool
}

// IsInt reports whether the field takes whole numbers.
func (f *Field) IsInt() bool { return f.Kind == reflect.Int }

// IsBool reports whether the field is a switch.
func (f *Field) IsBool() bool { return f.Kind == reflect.Bool }

// GroupDoc returns the documentation of a parameter group.
func (m *MetaFile) GroupDoc(group string) string {
	if d, ok := m.Groups[group]; ok {
		return d
	}
	return generatedGroupDocs[group]
}

// Fields lists the editable scalar parameters of DefaultParams, in struct order.
func (m *MetaFile) Fields() []Field {
	var fields []Field
	tp := reflect.TypeOf(params.DefaultParams{})
	for i := range tp.NumField() {
		group := tp.Field(i)
		if group.Type.Kind() != reflect.Struct {
			continue
		}
		for j := range group.Type.NumField() {
			f := group.Type.Field(j)
			switch f.Type.Kind() {
			case reflect.Float64, reflect.Float32, reflect.Int, reflect.Bool:
			default:
				continue
			}
			path := group.Name + "." + f.Name
			meta := m.Params[path]
			if meta.Hidden {
				continue
			}
			doc := generatedDocs[group.Type.Name()+"."+f.Name]
			field := Field{
				Path: path, Group: group.Name, Name: f.Name, Kind: f.Type.Kind(),
				Doc: doc.Text, Unit: doc.Unit, Advanced: meta.Advanced,
			}
			if meta.Doc != "" {
				field.Doc = meta.Doc
			}
			if meta.Unit != "" {
				field.Unit = meta.Unit
			}
			if meta.Min != nil && meta.Max != nil {
				field.Min, field.Max, field.HasRange = *meta.Min, *meta.Max, true
			}
			fields = append(fields, field)
		}
	}
	return fields
}
