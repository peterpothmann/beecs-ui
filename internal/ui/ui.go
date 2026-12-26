package ui

import (
	"fmt"
	"image"
	"io/fs"
	"os"
	"strings"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mlange-42/beecs/params"
	"github.com/mlange-42/beecs/util"
	"github.com/peterpothmann/beecs-ui/data"
	"github.com/peterpothmann/beecs-ui/internal/config"
	"github.com/peterpothmann/beecs-ui/internal/paramedit"
	"github.com/peterpothmann/beecs-ui/internal/plot"
	"github.com/peterpothmann/beecs-ui/internal/res"
	"github.com/peterpothmann/beecs-ui/internal/sim"
)

// UI is the complete user interface on top of a session.
type UI struct {
	ui      *ebitenui.UI
	session *sim.Session
	fonts   res.Fonts
	sprites res.Sprites
	meta    *paramedit.MetaFile

	infoLabel   *widget.Text
	speedLabel  *widget.Text
	pauseButton *widget.Button
	speedSlider *widget.Slider

	tabs      *widget.TabBook
	plotsTab  *widget.TabBookTab
	params    *paramsTab
	activeTab *widget.TabBookTab

	base        params.CustomParams // the parameters at the start, target of "Reset"
	pending     params.CustomParams // values of the parameters tab, used by the next restart
	pendingSeed int
	message     string // last message or error, shown in the top bar

	images        []ImagePanel
	imageGrid     *widget.Container
	gridSize      image.Point
	layoutUpdated bool
	ctx           plot.Context
}

// New creates the UI for the session. Layout is a built-in layout name or a JSON file.
func New(session *sim.Session, layout string, tab string) (*UI, error) {
	meta, err := paramedit.ParseMeta(data.ParamsMeta)
	if err != nil {
		return nil, err
	}
	patches, err := paramedit.LoadPatchPresets(data.Scenarios, "scenarios/patches")
	if err != nil {
		return nil, err
	}
	start := session.Runs()[0].Params
	ui := &UI{
		session:     session,
		fonts:       res.NewFonts(data.Fonts, "fonts"),
		sprites:     res.NewSprites(data.Images, "images"),
		meta:        meta,
		base:        start,
		pending:     start,
		pendingSeed: session.Seed(),
	}

	lay, err := loadLayout(data.Layouts, layout)
	if err != nil {
		return nil, err
	}

	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	root.AddChild(ui.createUI(lay, patches, tab))
	ui.ui = &ebitenui.UI{Container: root}
	return ui, nil
}

func loadLayout(layouts fs.FS, layout string) (*config.Layout, error) {
	const panels = "layouts/templates/panels.json"
	if strings.HasSuffix(layout, ".json") {
		return config.FromFile(os.DirFS("."), layout, layouts, panels)
	}
	return config.FromFile(layouts, fmt.Sprintf("layouts/%s.json", layout), layouts, panels)
}

// HasFocus reports whether a text input takes keyboard input, so shortcuts must be ignored.
func (ui *UI) HasFocus() bool {
	_, ok := ui.ui.GetFocusedWidget().(*widget.TextInput)
	return ok
}

// Restart starts new runs with the values of the parameters tab and its seed.
func (ui *UI) Restart() {
	p := ui.session.Params()
	p[0] = ui.pending
	if err := ui.session.Restart(p, ui.pendingSeed); err != nil {
		ui.message = err.Error()
		return
	}
	ui.message = ""
}

// setParam sets a pending value, applied by the next restart.
func (ui *UI) setParam(path string, value any) {
	if err := paramedit.Set(&ui.pending.Parameters, path, value); err != nil {
		ui.message = err.Error()
	}
}

// NewSeed draws a seed and restarts.
func (ui *UI) NewSeed() {
	ui.pendingSeed = sim.DrawSeed()
	ui.Restart()
}

// loadParams replaces the pending parameters by a JSON parameter file and restarts.
func (ui *UI) loadParams(name string, content []byte) {
	p := params.CustomParams{Parameters: params.Default()}
	if err := p.FromJSON(content); err != nil {
		ui.message = fmt.Sprintf("%s: %v", name, err)
		return
	}
	p.Parameters.WorkingDirectory.Path = ui.base.Parameters.WorkingDirectory.Path
	if err := sim.Validate(&p.Parameters); err != nil {
		ui.message = fmt.Sprintf("%s: %v (files referenced by a dropped file are read relative to %s; use -p to load it)",
			name, err, p.Parameters.WorkingDirectory.Path)
		return
	}
	ui.pending = p
	if p.Parameters.RandomSeed.Seed > 0 {
		ui.pendingSeed = p.Parameters.RandomSeed.Seed
	}
	ui.Restart()
	if ui.message == "" {
		ui.message = "loaded " + name
	}
}

// saveParams saves the pending parameters with the seed as JSON.
func (ui *UI) saveParams() {
	p := ui.pending
	p.Parameters.RandomSeed.Seed = ui.pendingSeed
	js, err := p.ToJSON()
	if err != nil {
		ui.message = err.Error()
		return
	}
	name := fmt.Sprintf("beecs-params-%d.json", ui.pendingSeed)
	where, err := saveFile(name, js)
	if err != nil {
		ui.message = err.Error()
		return
	}
	ui.message = "saved " + where
}

func (ui *UI) handleDrop() {
	files := ebiten.DroppedFiles()
	if files == nil {
		return
	}
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			continue
		}
		content, err := fs.ReadFile(files, e.Name())
		if err != nil {
			ui.message = err.Error()
			return
		}
		ui.loadParams(e.Name(), content)
		return
	}
	ui.message = "drop a .json parameter file to load it"
}

// Update the UI state from the session.
func (ui *UI) Update() {
	ui.handleDrop()

	s := ui.session
	shown, latest := s.Shown(), s.Latest()

	info := fmt.Sprintf("Day %d | %s", latest, DayLabel(latest))
	if s.Viewing() {
		info = fmt.Sprintf("Day %d | viewing day %d (%s)", latest, shown, DayLabel(shown))
	}
	info += fmt.Sprintf(" | seed %d", s.Seed())
	if err := s.Runs()[0].Err(); err != nil {
		info += " | error: " + err.Error()
	} else if s.Finished() {
		info += " | finished"
	}
	if ui.message != "" {
		info += " | " + ui.message
	}
	ui.infoLabel.Label = info

	if s.Clock.Paused && !s.FastForwarding() {
		ui.pauseButton.Text().Label = ">>"
	} else {
		ui.pauseButton.Text().Label = "||"
	}
	ui.speedSlider.Current = s.Clock.Speed
	ui.speedLabel.Label = fmt.Sprintf("%5g d/s", s.Clock.DaysPerSecond())

	if ui.activeTab == ui.params.tab {
		ui.params.update()
	}

	ui.ui.Update()
}

// Draw the UI.
func (ui *UI) Draw(screen *ebiten.Image) {
	if ui.activeTab == ui.plotsTab {
		ui.drawPlots()
	}
	ui.ui.Draw(screen)
}

func (ui *UI) drawPlots() {
	sx, sy := ui.imageGrid.GetWidget().Rect.Dx(), ui.imageGrid.GetWidget().Rect.Dy()
	if ui.layoutUpdated || ui.gridSize.X != sx || ui.gridSize.Y != sy {
		for i := range ui.images {
			ui.images[i].Resize()
		}
		ui.gridSize = image.Pt(sx, sy)
		ui.layoutUpdated = !ui.layoutUpdated
	}

	s := ui.session
	ui.ctx.Runs = ui.ctx.Runs[:0]
	for _, r := range s.Runs() {
		ui.ctx.Runs = append(ui.ctx.Runs, r.History())
	}
	ui.ctx.Shown, ui.ctx.Latest = s.Shown(), s.Latest()
	for i := range ui.images {
		ui.images[i].Draw(&ui.ctx, s.Version())
	}
}

// DayLabel returns the date of a day, e.g. "May  3, year 1". Day 0 is the start.
func DayLabel(day int) string {
	if day <= 0 {
		return "start"
	}
	date := util.TickToDate(int64(day - 1))
	return fmt.Sprintf("%s, year %d", date.Format("Jan _2"), date.Year()+1)
}

func (ui *UI) createUI(layout *config.Layout, patches []paramedit.PatchPreset, tab string) *widget.Container {
	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(ui.sprites.Background),
		gridLayout([]bool{true}, []bool{false, true}, 4, 0),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionEnd,
				VerticalPosition:   widget.AnchorLayoutPositionStart,
				StretchHorizontal:  true,
				StretchVertical:    true,
			}),
			widget.WidgetOpts.MinSize(40, 10),
		),
	)

	root.AddChild(ui.createTopBar())

	ui.plotsTab = ui.newTab("Plots")
	ui.plotsTab.AddChild(ui.createPlots(layout))
	ui.params = newParamsTab(ui, patches)

	tabs := []*widget.TabBookTab{ui.plotsTab, ui.params.tab}
	names := []string{"plots", "parameters"}
	ui.activeTab = ui.plotsTab
	for i, n := range names {
		if strings.EqualFold(n, tab) {
			ui.activeTab = tabs[i]
		}
	}
	ui.tabs = widget.NewTabBook(
		widget.TabBookOpts.TabButtonImage(ui.defaultButtonImage()),
		widget.TabBookOpts.TabButtonText(ui.fonts.Default, &widget.ButtonTextColor{Idle: ui.sprites.TextColor}),
		widget.TabBookOpts.TabButtonOpts(
			widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(5)),
			widget.ButtonOpts.DisableDefaultKeys(),
		),
		widget.TabBookOpts.TabButtonSpacing(4),
		widget.TabBookOpts.Spacing(4),
		widget.TabBookOpts.Tabs(tabs...),
		widget.TabBookOpts.InitialTab(ui.activeTab),
		widget.TabBookOpts.TabSelectedHandler(func(args *widget.TabBookTabSelectedEventArgs) {
			ui.activeTab = args.Tab
		}),
		widget.TabBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.GridLayoutData{}),
		)),
	)
	root.AddChild(ui.tabs)

	return root
}

func (ui *UI) newTab(label string) *widget.TabBookTab {
	return widget.NewTabBookTab(label,
		gridLayout([]bool{true}, []bool{true}, 0, 0),
	)
}
