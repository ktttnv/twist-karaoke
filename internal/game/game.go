package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/ktttnv/twist-karaoke/internal/audio"
)

type Game struct {
	capture      *audio.Capture
	current      Screen
	displayScale float64
	layoutScale  float64
	ui           *UI
}

func New(c *audio.Capture) *Game {
	g := &Game{capture: c, displayScale: 1.0, layoutScale: 1.0}
	g.ui = NewUI(g)
	g.current = NewMenuScreen(g)
	return g
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}

	if g.current == nil {
		return nil
	}
	next, err := g.current.Update()
	if err != nil {
		return err
	}
	if next != nil {
		g.current = next
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.current == nil {
		return
	}

	g.current.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	panic("Layout is not called when LayoutF is implemented")
}

func (g *Game) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	g.displayScale = ebiten.Monitor().DeviceScaleFactor()
	if g.displayScale <= 0 {
		g.displayScale = 1.0
	}

	g.layoutScale = math.Min(outsideWidth/960.0, outsideHeight/540.0)
	if g.layoutScale <= 0 {
		g.layoutScale = 1.0
	}

	return math.Max(1, outsideWidth*g.displayScale), math.Max(1, outsideHeight*g.displayScale)
}
