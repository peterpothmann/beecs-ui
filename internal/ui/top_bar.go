package ui

import (
	"github.com/ebitenui/ebitenui/widget"
	"github.com/peterpothmann/beecs-ui/internal/sim"
)

func (ui *UI) createTopBar() *widget.Container {
	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(ui.sprites.Background),
		gridLayout([]bool{true, false}, []bool{true}, 4, 0),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.GridLayoutData{}),
			widget.WidgetOpts.MinSize(40, 10),
		),
	)

	root.AddChild(ui.createTopBarLabels())
	root.AddChild(ui.createTopBarButtons())

	return root
}

func (ui *UI) createTopBarLabels() *widget.Container {
	labels := widget.NewContainer(
		rowLayout(widget.DirectionHorizontal, 4, 4),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.GridLayoutData{}),
			widget.WidgetOpts.MinSize(200, 10),
		),
	)
	ui.infoLabel = ui.label("", widget.TextPositionStart)

	labels.AddChild(ui.infoLabel)
	return labels
}

func (ui *UI) createTopBarButtons() *widget.Container {
	buttons := widget.NewContainer(
		rowLayout(widget.DirectionHorizontal, 4, 4),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.GridLayoutData{}),
			widget.WidgetOpts.MinSize(40, 10),
		),
	)
	s := ui.session

	ui.speedSlider = ui.slider(0, len(sim.Speeds)-1, s.Clock.Speed, 140, false, func(args *widget.SliderChangedEventArgs) {
		s.Clock.Speed = args.Slider.Current
	})
	ui.speedLabel = ui.label("    1 d/s", widget.TextPositionEnd)

	restart := ui.button("<<", func(args *widget.ButtonClickedEventArgs) { ui.Restart() })
	back := ui.button("<", func(args *widget.ButtonClickedEventArgs) {
		s.Clock.Paused = true
		s.ViewBack(1)
	})
	ui.pauseButton = ui.button(">>", func(args *widget.ButtonClickedEventArgs) { s.TogglePause() })
	step := ui.button(">", func(args *widget.ButtonClickedEventArgs) { s.StepOnce() })
	month := ui.button(">M", func(args *widget.ButtonClickedEventArgs) { s.RunDays(30) })
	year := ui.button(">Y", func(args *widget.ButtonClickedEventArgs) { s.RunDays(365) })

	buttons.AddChild(ui.speedSlider)
	buttons.AddChild(ui.speedLabel)
	buttons.AddChild(restart)
	buttons.AddChild(back)
	buttons.AddChild(ui.pauseButton)
	buttons.AddChild(step)
	buttons.AddChild(month)
	buttons.AddChild(year)

	return buttons
}
