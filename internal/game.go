package game

import (
	"errors"
	"image"
	"image/png"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/peterpothmann/beecs-ui/internal/sim"
	"github.com/peterpothmann/beecs-ui/internal/ui"
)

// holdDelay is the number of frames a key must be held before it repeats at the selected speed.
const holdDelay = 15

// Game is the ebiten.Game of the UI. It owns the session and the widgets.
type Game struct {
	session *sim.Session
	ui      *ui.UI

	screenshot string // save a screenshot to this file and exit, "" for none
	frames     int
	shotErr    error
}

// errScreenshotDone ends the game loop after a screenshot.
var errScreenshotDone = errors.New("screenshot saved")

func (g *Game) Update() error {
	if g.screenshot != "" && g.frames >= 3 {
		if g.shotErr != nil {
			return g.shotErr
		}
		return errScreenshotDone
	}
	if !g.ui.HasFocus() {
		g.handleKeys()
	}
	g.session.Update()
	g.ui.Update()
	return nil
}

func (g *Game) handleKeys() {
	s := g.session
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl)

	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		s.TogglePause()
	}
	// → shows the next day. Held down, it runs at the selected speed. Ctrl+→ runs a month, Ctrl+Alt+→ a year.
	switch d := inpututil.KeyPressDuration(ebiten.KeyArrowRight); {
	case d == 1 && ctrl && ebiten.IsKeyPressed(ebiten.KeyAlt):
		s.RunDays(365)
	case d == 1 && ctrl:
		s.RunDays(30)
	case d == 1:
		s.StepOnce()
	case d > holdDelay && !ctrl:
		s.Clock.Paused = true
		s.Advance()
	}
	// ← shows the day before. Held down, it goes back at the selected speed.
	switch d := inpututil.KeyPressDuration(ebiten.KeyArrowLeft); {
	case d == 1:
		s.Clock.Paused = true
		s.ViewBack(1)
	case d > holdDelay:
		s.Clock.Paused = true
		s.Retreat()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyHome) {
		s.Clock.Paused = true
		s.ViewDay(0)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnd) {
		s.ViewDay(s.Latest())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyBracketRight) {
		s.Clock.Faster()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyBracketLeft) {
		s.Clock.Slower()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.ui.Restart()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	s := ebiten.DeviceScaleFactor()
	return int(float64(outsideWidth) * s), int(float64(outsideHeight) * s)
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.ui.Draw(screen)
	if g.screenshot != "" {
		g.frames++
		if g.frames == 3 { // the first frames may not have the final layout
			g.shotErr = saveScreenshot(screen, g.screenshot)
		}
	}
}

func saveScreenshot(screen *ebiten.Image, path string) error {
	img := image.NewRGBA(screen.Bounds())
	screen.ReadPixels(img.Pix)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
