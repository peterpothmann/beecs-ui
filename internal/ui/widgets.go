package ui

import (
	"image/color"
	"math"
	"strings"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/peterpothmann/beecs-ui/internal/config"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/vgimg"
)

var (
	colorChanged = color.RGBA{190, 90, 0, 255}
	colorError   = color.RGBA{190, 0, 0, 255}
)

func (ui *UI) defaultButtonImage() *widget.ButtonImage {
	return &widget.ButtonImage{
		Idle:     ui.sprites.Background,
		Hover:    ui.sprites.BackgroundHover,
		Pressed:  ui.sprites.BackgroundPressed,
		Disabled: ui.sprites.BackgroundPressed,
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

// button creates a button. Focused buttons do not react to Space and Enter, which are shortcuts.
func (ui *UI) button(text string, handler func(args *widget.ButtonClickedEventArgs)) *widget.Button {
	return widget.NewButton(
		widget.ButtonOpts.Image(ui.defaultButtonImage()),
		widget.ButtonOpts.Text(text, ui.fonts.Default, &widget.ButtonTextColor{
			Idle:     ui.sprites.TextColor,
			Disabled: color.RGBA{150, 150, 150, 255},
		}),
		widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(5)),
		widget.ButtonOpts.ClickedHandler(handler),
		widget.ButtonOpts.DisableDefaultKeys(),
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		})),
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

// wrappedLabel creates a label that wraps at maxWidth pixels.
func (ui *UI) wrappedLabel(text string, maxWidth float64) *widget.Text {
	return widget.NewText(
		widget.TextOpts.Text(text, ui.fonts.Default, ui.sprites.TextColor),
		widget.TextOpts.MaxWidth(maxWidth),
		widget.TextOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)
}

// toolTip creates a tooltip with the text wrapped to about 60 characters per line.
func (ui *UI) toolTip(text string) *widget.ToolTip {
	return widget.NewTextToolTip(wrapText(text, 60), ui.fonts.Default, ui.sprites.TextColor,
		eimage.NewNineSliceColor(color.RGBA{255, 250, 225, 255}))
}

// wrapText breaks text into lines of at most width characters.
func wrapText(text string, width int) string {
	var b strings.Builder
	n := 0
	for i, w := range strings.Fields(text) {
		if i > 0 {
			if n+1+len(w) > width {
				b.WriteByte('\n')
				n = 0
			} else {
				b.WriteByte(' ')
				n++
			}
		}
		b.WriteString(w)
		n += len(w)
	}
	return b.String()
}

func (ui *UI) textInput(width int, handler func(text string)) *widget.TextInput {
	return widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(width, 10),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}),
		),
		widget.TextInputOpts.Image(&widget.TextInputImage{
			Idle:     eimage.NewNineSliceColor(color.RGBA{232, 232, 232, 255}),
			Disabled: eimage.NewNineSliceColor(color.RGBA{220, 220, 220, 255}),
		}),
		widget.TextInputOpts.Face(ui.fonts.Default),
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Idle:          ui.sprites.TextColor,
			Disabled:      color.RGBA{120, 120, 120, 255},
			Caret:         ui.sprites.TextColor,
			DisabledCaret: color.RGBA{120, 120, 120, 255},
		}),
		widget.TextInputOpts.Padding(widget.Insets{Left: 4, Right: 4, Top: 2, Bottom: 2}),
		widget.TextInputOpts.CaretOpts(widget.CaretOpts.Size(ui.fonts.Default, 2)),
		widget.TextInputOpts.ChangedHandler(func(args *widget.TextInputChangedEventArgs) {
			handler(args.InputText)
		}),
	)
}

func (ui *UI) checkbox(handler func(checked bool)) *widget.Checkbox {
	unchecked := ebiten.NewImage(12, 12)
	unchecked.Fill(color.Transparent)
	checked := ebiten.NewImage(12, 12)
	checked.Fill(ui.sprites.TextColor)

	return widget.NewCheckbox(
		widget.CheckboxOpts.ButtonOpts(
			widget.ButtonOpts.WidgetOpts(
				widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}),
				widget.WidgetOpts.MinSize(22, 22),
			),
			widget.ButtonOpts.Image(ui.defaultButtonImage()),
			widget.ButtonOpts.DisableDefaultKeys(),
		),
		widget.CheckboxOpts.Image(&widget.CheckboxGraphicImage{
			Unchecked: &widget.GraphicImage{Idle: unchecked},
			Checked:   &widget.GraphicImage{Idle: checked},
		}),
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			handler(args.State == widget.WidgetChecked)
		}),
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
