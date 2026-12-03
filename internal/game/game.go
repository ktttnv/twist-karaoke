package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	ebitenaudio "github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	gameaudio "github.com/ktttnv/twist-karaoke/internal/audio"
)

type Game struct {
	capture      *gameaudio.Capture
	current      Screen
	displayScale float64
	layoutScale  float64
	ui           *UI
	audioCtx     *ebitenaudio.Context
}

const sampleRate = 44100

func New(c *gameaudio.Capture) *Game {
	g := &Game{
		capture:      c,
		displayScale: 1.0,
		layoutScale:  1.0,
		audioCtx:     ebitenaudio.NewContext(sampleRate),
	}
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
