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

	infoLabel   *widget.Text
	speedLabel  *widget.Text
	pauseButton *widget.Button
	speedSlider *widget.Slider

	pending params.CustomParams // values of the parameter panel, used by the next restart
	message string              // last error, shown in the top bar

	images        []ImagePanel
	imageGrid     *widget.Container
	gridSize      image.Point
	layoutUpdated bool
	ctx           plot.Context
}

// New creates the UI for the session. Layout is a built-in layout name or a JSON file.
func New(session *sim.Session, layout string) (*UI, error) {
	ui := &UI{
		session: session,
		fonts:   res.NewFonts(data.Fonts, "fonts"),
		sprites: res.NewSprites(data.Images, "images"),
		pending: session.Runs()[0].Params,
	}

	lay, err := loadLayout(data.Layouts, layout)
	if err != nil {
		return nil, err
	}

	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	root.AddChild(ui.createUI(lay))
	ui.ui = &ebitenui.UI{Container: root}
	return ui, nil
}

func loadLayout(layouts fs.FS, layout string) (*config.Layout, error) {
	const pars, panels = "layouts/templates/params.json", "layouts/templates/panels.json"
	if strings.HasSuffix(layout, ".json") {
		return config.FromFile(os.DirFS("."), layout, layouts, pars, panels)
	}
	return config.FromFile(layouts, fmt.Sprintf("layouts/%s.json", layout), layouts, pars, panels)
}

// HasFocus reports whether a widget takes keyboard input, so shortcuts must be ignored.
func (ui *UI) HasFocus() bool {
	return ui.ui.GetFocusedWidget() != nil
}

// Restart starts new runs with the values of the parameter panel and the same seed.
func (ui *UI) Restart() {
	p := ui.session.Params()
	p[0] = ui.pending
	if err := ui.session.Restart(p, ui.session.Seed()); err != nil {
		ui.message = err.Error()
		return
	}
	ui.message = ""
}

// Update the UI state from the session.
func (ui *UI) Update() {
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

	ui.ui.Update()
}

// Draw the UI.
func (ui *UI) Draw(screen *ebiten.Image) {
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

	ui.ui.Draw(screen)
}

// DayLabel returns the date of a day, e.g. "May  3, year 1". Day 0 is the start.
func DayLabel(day int) string {
	if day <= 0 {
		return "start"
	}
	date := util.TickToDate(int64(day - 1))
	return fmt.Sprintf("%s, year %d", date.Format("Jan _2"), date.Year()+1)
}

func (ui *UI) createUI(layout *config.Layout) *widget.Container {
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
	root.AddChild(ui.createMainPanel(layout))

	return root
}

func (ui *UI) createMainPanel(layout *config.Layout) *widget.Container {
	root := widget.NewContainer(
		gridLayout([]bool{false, true}, []bool{true}, 4, 0),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.GridLayoutData{}),
			widget.WidgetOpts.MinSize(40, 10),
		),
	)

	root.AddChild(ui.createLeftPanel(layout))
	root.AddChild(ui.createRightPanel(layout))

	return root
}
