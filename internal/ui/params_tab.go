package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/peterpothmann/beecs-ui/internal/paramedit"
)

const sliderSteps = 1000

// paramRow is the editor of one parameter.
type paramRow struct {
	f      paramedit.Field
	box    *widget.Container
	label  *widget.Text
	input  *widget.TextInput
	check  *widget.Checkbox
	slider *widget.Slider
	reset  *widget.Button
}

type paramGroup struct {
	header *widget.Container
	rows   []*paramRow
}

type paramsTab struct {
	ui      *UI
	tab     *widget.TabBookTab
	patches []paramedit.PatchPreset

	groups []paramGroup
	rows   []*paramRow
	list   *widget.Container

	seedInput    *widget.TextInput
	weatherLabel *widget.Text
	patchesLabel *widget.Text
	status       *widget.Text
	showAdvanced bool
}

func newParamsTab(ui *UI, patches []paramedit.PatchPreset) *paramsTab {
	t := &paramsTab{ui: ui, patches: patches}
	t.tab = ui.newTab("Parameters")

	root := widget.NewContainer(
		gridLayout([]bool{true}, []bool{false, true}, 4, 4),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.GridLayoutData{})),
	)
	root.AddChild(t.createHeader())

	scroll, content := ui.scrollPanel(0)
	t.list = content
	t.createRows()
	t.layoutRows()
	root.AddChild(scroll)

	t.tab.AddChild(root)
	return t
}

func (t *paramsTab) createHeader() *widget.Container {
	ui := t.ui
	header := widget.NewContainer(
		rowLayout(widget.DirectionVertical, 4, 4),
		widget.ContainerOpts.BackgroundImage(ui.sprites.Background),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.GridLayoutData{})),
	)
	line := func() *widget.Container {
		c := widget.NewContainer(rowLayout(widget.DirectionHorizontal, 6, 0))
		header.AddChild(c)
		return c
	}

	run := line()
	seedLabel := ui.label("Seed", widget.TextPositionStart)
	seedLabel.GetWidget().ToolTip = ui.toolTip("Seed of the random numbers. Applying changed parameters keeps the seed, " +
		"so runs stay comparable. New seed draws a seed and restarts.")
	run.AddChild(seedLabel)
	t.seedInput = ui.textInput(130, func(text string) {
		v, err := strconv.Atoi(strings.TrimSpace(text))
		if err != nil || v <= 0 {
			return
		}
		ui.pendingSeed = v
	})
	run.AddChild(t.seedInput)
	run.AddChild(ui.button("New seed", func(args *widget.ButtonClickedEventArgs) { ui.NewSeed() }))
	run.AddChild(ui.label("   Weather", widget.TextPositionStart))
	run.AddChild(ui.button("<", func(args *widget.ButtonClickedEventArgs) { t.cycleWeather(-1) }))
	t.weatherLabel = ui.label("", widget.TextPositionCenter)
	t.weatherLabel.GetWidget().MinWidth = 190
	run.AddChild(t.weatherLabel)
	run.AddChild(ui.button(">", func(args *widget.ButtonClickedEventArgs) { t.cycleWeather(1) }))
	run.AddChild(ui.label("   Patches", widget.TextPositionStart))
	run.AddChild(ui.button("<", func(args *widget.ButtonClickedEventArgs) { t.cyclePatches(-1) }))
	t.patchesLabel = ui.label("", widget.TextPositionCenter)
	t.patchesLabel.GetWidget().MinWidth = 150
	run.AddChild(t.patchesLabel)
	run.AddChild(ui.button(">", func(args *widget.ButtonClickedEventArgs) { t.cyclePatches(1) }))

	actions := line()
	actions.AddChild(ui.button("Apply (restart)", func(args *widget.ButtonClickedEventArgs) { ui.Restart() }))
	actions.AddChild(ui.button("Reset all", func(args *widget.ButtonClickedEventArgs) {
		ui.pending = ui.base
		ui.message = "values reset to the start, apply to restart"
	}))
	actions.AddChild(ui.button("Save JSON", func(args *widget.ButtonClickedEventArgs) { ui.saveParams() }))
	actions.AddChild(ui.label("   Show advanced", widget.TextPositionStart))
	actions.AddChild(ui.checkbox(func(checked bool) {
		t.showAdvanced = checked
		t.layoutRows()
	}))

	t.status = ui.wrappedLabel("", 1200)
	header.AddChild(t.status)
	return header
}

func (t *paramsTab) createRows() {
	ui := t.ui
	var group *paramGroup
	for _, f := range ui.meta.Fields() {
		if group == nil || f.Group != groupName(group) {
			t.groups = append(t.groups, paramGroup{header: t.groupHeader(f.Group)})
			group = &t.groups[len(t.groups)-1]
		}
		r := t.newRow(f)
		group.rows = append(group.rows, r)
		t.rows = append(t.rows, r)
	}
}

func groupName(g *paramGroup) string {
	return g.header.GetWidget().CustomData.(string)
}

func (t *paramsTab) groupHeader(name string) *widget.Container {
	ui := t.ui
	c := widget.NewContainer(
		rowLayout(widget.DirectionHorizontal, 4, 2),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
			widget.WidgetOpts.CustomData(name),
		),
	)
	l := ui.label("== "+name+" ==", widget.TextPositionStart)
	if doc := ui.meta.GroupDoc(name); doc != "" {
		l.GetWidget().ToolTip = ui.toolTip(doc)
	}
	c.AddChild(l)
	return c
}

// layoutRows fills the list with the groups and rows that are shown.
func (t *paramsTab) layoutRows() {
	t.list.RemoveChildren()
	for _, g := range t.groups {
		added := false
		for _, r := range g.rows {
			if r.f.Advanced && !t.showAdvanced {
				continue
			}
			if !added {
				t.list.AddChild(g.header)
				added = true
			}
			t.list.AddChild(r.box)
		}
	}
}

func (t *paramsTab) newRow(f paramedit.Field) *paramRow {
	ui := t.ui
	r := &paramRow{f: f}
	r.box = widget.NewContainer(
		rowLayout(widget.DirectionVertical, 2, 4),
		widget.ContainerOpts.BackgroundImage(ui.sprites.Background),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	line := widget.NewContainer(
		gridLayout([]bool{true, false, false, false, false, false}, []bool{true}, 6, 0),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	r.box.AddChild(line)

	r.label = ui.label(f.Path, widget.TextPositionStart)
	doc := f.Doc
	if f.Unit != "" && f.Unit != "-" {
		doc += " Unit: " + f.Unit + "."
	}
	if f.Advanced {
		doc += " (advanced)"
	}
	r.label.GetWidget().ToolTip = ui.toolTip(doc)
	line.AddChild(r.label)

	if f.IsBool() {
		r.check = ui.checkbox(func(checked bool) { ui.setParam(f.Path, checked) })
		line.AddChild(r.check)
		line.AddChild(ui.label("", widget.TextPositionStart))
		line.AddChild(ui.label("", widget.TextPositionStart))
		line.AddChild(ui.label("", widget.TextPositionStart))
	} else {
		r.input = ui.textInput(130, func(text string) {
			v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
			if err != nil || (f.IsInt() && v != math.Trunc(v)) {
				return
			}
			ui.setParam(f.Path, v)
		})
		line.AddChild(r.input)
		unit := ui.label(f.Unit, widget.TextPositionStart)
		unit.GetWidget().MinWidth = 110
		line.AddChild(unit)
		line.AddChild(ui.button("-", func(args *widget.ButtonClickedEventArgs) { t.step(r, -1) }))
		line.AddChild(ui.button("+", func(args *widget.ButtonClickedEventArgs) { t.step(r, 1) }))
	}
	r.reset = ui.button("reset", func(args *widget.ButtonClickedEventArgs) {
		v, err := paramedit.Get(&ui.base.Parameters, f.Path)
		if err == nil {
			ui.setParam(f.Path, v)
		}
	})
	r.reset.GetWidget().ToolTip = ui.toolTip("Set the value of the start again.")
	line.AddChild(r.reset)

	if f.HasRange && !f.IsBool() {
		r.slider = ui.slider(0, r.steps(), 0, 0, true, func(args *widget.SliderChangedEventArgs) {
			if args.Current == r.sliderPos(t.value(r)) {
				return // the slider follows a value set elsewhere
			}
			ui.setParam(f.Path, r.sliderValue(args.Current))
		})
		r.box.AddChild(r.slider)
	}
	return r
}

func (t *paramsTab) value(r *paramRow) float64 {
	v, err := paramedit.Get(&t.ui.pending.Parameters, r.f.Path)
	if err != nil {
		return 0
	}
	switch x := v.(type) {
	case float64:
		return x
	case int:
		return float64(x)
	}
	return 0
}

func (r *paramRow) steps() int {
	if r.f.IsInt() && r.f.Max-r.f.Min <= sliderSteps {
		return int(r.f.Max - r.f.Min)
	}
	return sliderSteps
}

func (r *paramRow) sliderPos(v float64) int {
	pos := math.Round((v - r.f.Min) / (r.f.Max - r.f.Min) * float64(r.steps()))
	return int(max(0, min(pos, float64(r.steps()))))
}

func (r *paramRow) sliderValue(pos int) float64 {
	v := r.f.Min + float64(pos)/float64(r.steps())*(r.f.Max-r.f.Min)
	if r.f.IsInt() {
		return math.Round(v)
	}
	return cleanFloat(v)
}

func (t *paramsTab) step(r *paramRow, dir float64) {
	v := t.value(r)
	var next float64
	if v == 0 && r.f.HasRange && !r.f.IsInt() {
		next = cleanFloat(dir * (r.f.Max - r.f.Min) / 20)
	} else {
		next = stepNumber(v, dir)
	}
	if r.f.IsInt() {
		next = math.Round(next)
	}
	t.ui.setParam(r.f.Path, next)
}

func (t *paramsTab) cycleWeather(dir int) {
	ui := t.ui
	w := ui.meta.Weather
	i := paramedit.MatchWeather(w, &ui.pending.Parameters)
	i = (i + dir + len(w)) % len(w)
	if i < 0 {
		i = 0
	}
	paramedit.ApplyWeather(&ui.pending.Parameters, &w[i])
}

func (t *paramsTab) cyclePatches(dir int) {
	ui := t.ui
	i := paramedit.MatchPatches(t.patches, &ui.pending.Parameters)
	i = (i + dir + len(t.patches)) % len(t.patches)
	if i < 0 {
		i = 0
	}
	paramedit.ApplyPatches(&ui.pending.Parameters, &t.patches[i])
}

// update shows the pending values. Text inputs are only set while not being edited.
func (t *paramsTab) update() {
	ui := t.ui
	pending, base := &ui.pending.Parameters, &ui.base.Parameters

	for _, r := range t.rows {
		changed := paramedit.Changed(pending, base, r.f.Path)
		r.reset.GetWidget().Disabled = !changed
		if changed {
			r.label.Label, r.label.Color = r.f.Path+" *", colorChanged
		} else {
			r.label.Label, r.label.Color = r.f.Path, ui.sprites.TextColor
		}

		if r.check != nil {
			v, _ := paramedit.Get(pending, r.f.Path)
			want := widget.WidgetUnchecked
			if v == true {
				want = widget.WidgetChecked
			}
			if r.check.State() != want {
				r.check.SetState(want)
			}
			continue
		}
		v := t.value(r)
		if !r.input.IsFocused() {
			if text := formatNumber(v); r.input.GetText() != text {
				r.input.SetText(text)
			}
		}
		if r.slider != nil {
			r.slider.Current = r.sliderPos(v)
		}
	}

	if !t.seedInput.IsFocused() {
		if text := strconv.Itoa(ui.pendingSeed); t.seedInput.GetText() != text {
			t.seedInput.SetText(text)
		}
	}

	if i := paramedit.MatchWeather(ui.meta.Weather, pending); i >= 0 {
		t.weatherLabel.Label = ui.meta.Weather[i].Name
	} else {
		t.weatherLabel.Label = "custom"
	}
	if i := paramedit.MatchPatches(t.patches, pending); i >= 0 {
		t.patchesLabel.Label = t.patches[i].Name
	} else {
		t.patchesLabel.Label = "custom"
	}

	running := &ui.session.Runs()[0].Params.Parameters
	notApplied := ui.meta.CountChanged(pending, running)
	if ui.pendingSeed != ui.session.Seed() {
		notApplied++
	}
	fromStart := ui.meta.CountChanged(pending, base)
	status := fmt.Sprintf("%d values differ from the start (marked *). ", fromStart)
	if notApplied > 0 {
		status += fmt.Sprintf("%d changes are not applied yet: Apply restarts the run with seed %d. ", notApplied, ui.pendingSeed)
		t.status.Color = colorChanged
	} else {
		status += "The running model uses these values. "
		t.status.Color = ui.sprites.TextColor
	}
	status += "Hover a name for its description. Drop a parameter JSON file onto the window to load it."
	t.status.Label = status
}

// formatNumber shows a value without trailing zeros.
func formatNumber(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// cleanFloat removes floating point noise, e.g. 0.30000000000000004 -> 0.3.
func cleanFloat(v float64) float64 {
	r, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'g', 12, 64), 64)
	return r
}

// numberStep is the step of the - and + buttons: a tenth of the place of the leading digit (500 -> 10,
// 0.15 -> 0.01, -0.005 -> 0.0001), at least 1 for whole numbers.
func numberStep(v float64) float64 {
	if v == 0 {
		return 1
	}
	step := math.Pow(10, math.Floor(math.Log10(math.Abs(v)))-1)
	if v == math.Trunc(v) {
		step = max(step, 1)
	}
	return step
}

// stepNumber adds dir steps to v and removes floating point noise.
func stepNumber(v, dir float64) float64 {
	return cleanFloat(v + dir*numberStep(v))
}
