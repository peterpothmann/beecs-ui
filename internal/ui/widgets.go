package ui

import (
	"image/color"
	"log"
	"math"
	"strconv"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/peterpothmann/beecs-ui/internal/config"
	"github.com/peterpothmann/beecs-ui/internal/paramedit"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/vgimg"
)

func (ui *UI) defaultButtonImage() *widget.ButtonImage {
	return &widget.ButtonImage{
		Idle:    ui.sprites.Background,
		Hover:   ui.sprites.BackgroundHover,
		Pressed: ui.sprites.BackgroundPressed,
	}
}

func rowLayout(d widget.Direction, space int, pad int) widget.ContainerOpt {
	return widget.ContainerOpts.Layout(
		widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(d),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(pad)),
			widget.RowLayoutOpts.Spacing(space),
		),
	)
}

func gridLayout(hStretch []bool, vStretch []bool, space int, pad int) widget.ContainerOpt {
	return widget.ContainerOpts.Layout(
		widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(len(hStretch)),
			widget.GridLayoutOpts.Stretch(hStretch, vStretch),
			widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(pad)),
			widget.GridLayoutOpts.Spacing(space, space),
		),
	)
}

func (ui *UI) button(text string, handler func(args *widget.ButtonClickedEventArgs)) *widget.Button {
	return widget.NewButton(
		widget.ButtonOpts.Image(ui.defaultButtonImage()),
		widget.ButtonOpts.Text(text, ui.fonts.Default, &widget.ButtonTextColor{
			Idle: ui.sprites.TextColor,
		}),
		widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(5)),
		widget.ButtonOpts.ClickedHandler(handler),
	)
}

func (ui *UI) label(text string, hPos widget.TextPosition) *widget.Text {
	return widget.NewText(
		widget.TextOpts.Text(text, ui.fonts.Default, ui.sprites.TextColor),
		widget.TextOpts.Position(hPos, widget.TextPositionCenter),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
		),
	)
}

func (ui *UI) slider(min, max, value int, width int, stretchRow bool, handler func(args *widget.SliderChangedEventArgs)) *widget.Slider {
	slider := widget.NewSlider(
		widget.SliderOpts.Direction(widget.DirectionHorizontal),
		widget.SliderOpts.MinMax(min, max),
		widget.SliderOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  stretchRow,
			}),
			widget.WidgetOpts.MinSize(width, 6),
		),
		widget.SliderOpts.Images(
			&widget.SliderTrackImage{
				Idle:  ui.sprites.BackgroundPressed,
				Hover: ui.sprites.BackgroundPressed,
			},
			&widget.ButtonImage{
				Idle:    ui.sprites.BackgroundHover,
				Hover:   ui.sprites.BackgroundHover,
				Pressed: ui.sprites.BackgroundHover,
			},
		),
		widget.SliderOpts.FixedHandleSize(6),
		widget.SliderOpts.TrackPadding(widget.Insets{Top: -4, Bottom: -4, Left: 4, Right: 12}),
		widget.SliderOpts.PageSizeFunc(func() int {
			return 1
		}),
		widget.SliderOpts.ChangedHandler(handler),
	)
	slider.Current = value

	return slider
}

// paramValue returns the pending value of a parameter. Layout errors are fatal at startup.
func (ui *UI) paramValue(parameter string) any {
	v, err := paramedit.Get(&ui.pending.Parameters, parameter)
	if err != nil {
		log.Fatal(err)
	}
	return v
}

// setParam sets a pending value, applied by the next restart.
func (ui *UI) setParam(parameter string, value any) {
	if err := paramedit.Set(&ui.pending.Parameters, parameter, value); err != nil {
		ui.message = err.Error()
	}
}

// changedMark returns "*" if the pending value differs from the running model.
func (ui *UI) changedMark(parameter string) string {
	running, err := paramedit.Get(&ui.session.Runs()[0].Params.Parameters, parameter)
	if err != nil || running == ui.paramValue(parameter) {
		return ""
	}
	return " *"
}

func (ui *UI) parameterSliderF(parameter string, units string, conf *config.SliderFloat) *widget.Container {
	root, labels, sliders := ui.parameterContainers()

	label := ui.label(strings.Replace(parameter, "params.", "", 1), widget.TextPositionStart)
	valueLabel := ui.label("100", widget.TextPositionEnd)

	vv, ok := ui.paramValue(parameter).(float64)
	if !ok {
		log.Fatalf("parameter %s is not a float", parameter)
	}
	prec := max(-1, int(math.Ceil(-math.Log10(conf.Precision))))
	valueLabel.Label = strconv.FormatFloat(vv, 'f', -1, 64) + units
	slider := ui.slider(int(conf.Min/conf.Precision), int(conf.Max/conf.Precision), int(vv/conf.Precision), 0, true, func(args *widget.SliderChangedEventArgs) {
		v := float64(args.Current) * conf.Precision
		ui.setParam(parameter, v)
		valueLabel.Label = strconv.FormatFloat(v, 'f', prec, 64) + units + ui.changedMark(parameter)
	})

	labels.AddChild(label)
	labels.AddChild(valueLabel)
	sliders.AddChild(slider)
	return root
}

func (ui *UI) parameterSliderI(parameter string, units string, conf *config.SliderInt) *widget.Container {
	root, labels, sliders := ui.parameterContainers()

	label := ui.label(strings.Replace(parameter, "params.", "", 1), widget.TextPositionStart)
	valueLabel := ui.label("100", widget.TextPositionEnd)

	value, ok := ui.paramValue(parameter).(int)
	if !ok {
		log.Fatalf("parameter %s is not an integer", parameter)
	}
	valueLabel.Label = strconv.Itoa(value) + units
	slider := ui.slider(conf.Min, conf.Max, value, 0, true, func(args *widget.SliderChangedEventArgs) {
		ui.setParam(parameter, args.Current)
		valueLabel.Label = strconv.Itoa(args.Current) + units + ui.changedMark(parameter)
	})

	labels.AddChild(label)
	labels.AddChild(valueLabel)
	sliders.AddChild(slider)
	return root
}

func (ui *UI) parameterContainers() (root, labels, sliders *widget.Container) {
	root = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(ui.sprites.Background),
		rowLayout(widget.DirectionVertical, 4, 4),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
			widget.WidgetOpts.MinSize(200, 10),
		),
	)
	labels = widget.NewContainer(
		gridLayout([]bool{true, false}, []bool{true}, 4, 0),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
			widget.WidgetOpts.MinSize(200, 10),
		),
	)
	sliders = widget.NewContainer(
		rowLayout(widget.DirectionVertical, 0, 4),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
			widget.WidgetOpts.MinSize(200, 12),
		),
	)
	root.AddChild(labels)
	root.AddChild(sliders)
	return root, labels, sliders
}

func (ui *UI) parameterToggle(parameter string) *widget.Container {
	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(ui.sprites.Background),
		gridLayout([]bool{true, false}, []bool{true}, 4, 4),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Stretch: true,
			}),
			widget.WidgetOpts.MinSize(200, 10),
		),
	)

	label := ui.label(strings.Replace(parameter, "params.", "", 1), widget.TextPositionStart)

	value, ok := ui.paramValue(parameter).(bool)
	if !ok {
		log.Fatalf("parameter %s is not a bool", parameter)
	}

	uncheckedImage := ebiten.NewImage(12, 12)
	uncheckedImage.Fill(color.Transparent)

	checkedImage := ebiten.NewImage(12, 12)
	checkedImage.Fill(ui.sprites.TextColor)

	toggle := widget.NewCheckbox(
		widget.CheckboxOpts.ButtonOpts(
			widget.ButtonOpts.WidgetOpts(
				widget.WidgetOpts.LayoutData(widget.RowLayoutData{}),
				widget.WidgetOpts.MinSize(20, 20),
			),
			widget.ButtonOpts.Image(ui.defaultButtonImage()),
		),
		widget.CheckboxOpts.Image(&widget.CheckboxGraphicImage{
			Unchecked: &widget.GraphicImage{
				Idle: uncheckedImage,
			},
			Checked: &widget.GraphicImage{
				Idle: checkedImage,
			},
		}),
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			ui.setParam(parameter, args.State == widget.WidgetChecked)
			label.Label = strings.Replace(parameter, "params.", "", 1) + ui.changedMark(parameter)
		}),
	)

	if value {
		toggle.SetState(widget.WidgetChecked)
	}

	root.AddChild(label)
	root.AddChild(toggle)

	return root
}

func (ui *UI) scrollPanel(width int) (*widget.Container, *widget.Container) {
	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(ui.sprites.Background),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(2),
			widget.GridLayoutOpts.Spacing(2, 0),
			widget.GridLayoutOpts.Stretch([]bool{true, false}, []bool{true}),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.GridLayoutData{}),
			widget.WidgetOpts.MinSize(width, 10),
		),
	)

	content := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(4),
		)),
	)

	scrollContainer := widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(content),
		widget.ScrollContainerOpts.StretchContentWidth(),
		widget.ScrollContainerOpts.Padding(widget.NewInsetsSimple(2)),
		widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{
			Idle: ui.sprites.Background,
			Mask: ui.sprites.Background,
		}),
	)
	root.AddChild(scrollContainer)

	pageSizeFunc := func() int {
		return int(math.Round(float64(scrollContainer.ViewRect().Dy()) / float64(content.GetWidget().Rect.Dy()) * 1000))
	}

	vSlider := widget.NewSlider(
		widget.SliderOpts.Direction(widget.DirectionVertical),
		widget.SliderOpts.MinMax(0, 1000),
		widget.SliderOpts.PageSizeFunc(pageSizeFunc),
		widget.SliderOpts.ChangedHandler(func(args *widget.SliderChangedEventArgs) {
			scrollContainer.ScrollTop = float64(args.Slider.Current) / 1000
		}),
		widget.SliderOpts.Images(
			&widget.SliderTrackImage{
				Idle:  ui.sprites.BackgroundHover,
				Hover: ui.sprites.BackgroundHover,
			},
			&widget.ButtonImage{
				Idle:    ui.sprites.BackgroundPressed,
				Hover:   ui.sprites.BackgroundPressed,
				Pressed: ui.sprites.BackgroundPressed,
			},
		),
	)
	scrollContainer.GetWidget().ScrolledEvent.AddHandler(func(args interface{}) {
		a := args.(*widget.WidgetScrolledEventArgs)
		p := max(pageSizeFunc()/3, 1)
		dy := math.Copysign(1.0, a.Y)
		vSlider.Current -= int(math.Round(dy * float64(p)))
	})

	root.AddChild(vSlider)

	return root, content
}

func (ui *UI) imagePanel(panel *config.LayoutPanel, height int) *widget.Container {
	img := ebiten.NewImage(1, 1)
	img.Fill(color.RGBA{180, 180, 180, 255})

	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(ui.sprites.Background),
		rowLayout(widget.DirectionVertical, imageMargin, imageMargin),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.GridLayoutData{}),
			widget.WidgetOpts.MinSize(10, height),
		),
	)

	graphic := widget.NewGraphic(
		widget.GraphicOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Stretch: true,
			}),
			widget.WidgetOpts.MinSize(10, 10),
		),
		widget.GraphicOpts.Image(img),
	)

	root.AddChild(graphic)

	ui.images = append(ui.images, ImagePanel{
		Container: root,
		Graphic:   graphic,
		Drawer:    panel.Drawer,
		Interval:  panel.DrawInterval,
		canvas: vgimg.New(
			vg.Points(float64(img.Bounds().Dx())),
			vg.Points(float64(img.Bounds().Dy()))),
	})

	return root
}
