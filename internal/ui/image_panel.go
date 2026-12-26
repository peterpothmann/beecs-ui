package ui

import (
	"image"
	"log"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/peterpothmann/beecs-ui/internal/plot"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/vgimg"
)

const imageMargin = 12

var scale = calcScaleCorrection()

// drawState is what a plot depends on. The plot is redrawn when it changes.
type drawState struct {
	version       uint64
	shown, latest int
}

type ImagePanel struct {
	Container *widget.Container
	Graphic   *widget.Graphic
	Drawer    plot.Drawer
	Interval  int // minimum frames between redraws
	canvas    *vgimg.Canvas

	drawn  drawState
	valid  bool // the image shows drawn
	frames int  // frames since the last redraw
}

func (p *ImagePanel) Resize() {
	if len(p.Container.Children()) > 0 {
		p.Container.RemoveChild(p.Graphic)
		return
	}
	ssx, ssy := p.Container.GetWidget().Rect.Dx(), p.Container.GetWidget().Rect.Dy()
	w, h := float64(ssx-2*imageMargin), float64(ssy-2*imageMargin)

	p.canvas = vgimg.New(
		vg.Points(w*scale),
		vg.Points(h*scale))
	tempImg := p.canvas.Image()

	img := ebiten.NewImage(tempImg.Bounds().Dx(), tempImg.Bounds().Dy())
	p.Graphic.Image = img

	p.Container.AddChild(p.Graphic)
	p.valid = false
}

// Draw redraws the plot if its data or the shown day changed, at most every Interval frames.
func (p *ImagePanel) Draw(ctx *plot.Context, version uint64) {
	p.frames++
	state := drawState{version: version, shown: ctx.Shown, latest: ctx.Latest}
	if p.valid && (state == p.drawn || p.frames < p.Interval) {
		return
	}
	p.Drawer.Draw(ctx, p.canvas)

	rgb, ok := p.canvas.Image().(*image.RGBA)
	if !ok {
		log.Fatal("not an RGBA image")
	}
	p.Graphic.Image.WritePixels(rgb.Pix)
	p.drawn, p.valid, p.frames = state, true, 0
}

// Calculate scale correction for scaled monitors.
func calcScaleCorrection() float64 {
	width := 100.0
	c := vgimg.New(vg.Points(width), vg.Points(width))
	img := c.Image()
	return width / float64(img.Bounds().Dx())
}
