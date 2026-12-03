package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type UI struct {
	game *Game
}

func NewUI(g *Game) *UI {
	return &UI{game: g}
}

func (u *UI) scale() float64 {
	s := u.game.layoutScale * u.game.displayScale
	if s <= 0 {
		return 1.0
	}
	return s
}

func (u *UI) Cursor() (int, int) {
	mx, my := ebiten.CursorPosition()
	s := u.scale()
	return int(float64(mx) / s), int(float64(my) / s)
}

func (u *UI) Text(screen *ebiten.Image, s string, x, y int, size float64, c color.Color) {
	scale := u.scale()
	opts := &text.DrawOptions{}
	opts.GeoM.Translate(float64(x)*scale, float64(y)*scale)
	opts.ColorScale.ScaleWithColor(c)
	face := &text.GoTextFace{
		Source: cyrillicFace.Source,
		Size:   size * scale,
	}
	text.Draw(screen, s, face, opts)
}

func (u *UI) Button(screen *ebiten.Image, b MenuButton) {
	scale := u.scale()
	x := float32(float64(b.rect.Min.X) * scale)
	y := float32(float64(b.rect.Min.Y) * scale)
	w := float32(float64(b.rect.Dx()) * scale)
	h := float32(float64(b.rect.Dy()) * scale)
	vector.FillRect(screen, x, y, w, h, color.RGBA{60, 60, 60, 255}, false)
	u.Text(screen, b.label, b.rect.Min.X+10, b.rect.Min.Y+10, 14, color.White)
}

func (u *UI) VolumeBar(screen *ebiten.Image, x, y, w, h, vol float64, c color.Color) {
	if vol < 0 {
		vol = 0
	}

	if vol > 1 {
		vol = 1
	}

	barH := vol * h
	scale := u.scale()
	vector.FillRect(screen, float32(x*scale), float32((y+h-barH)*scale), float32(w*scale), float32(barH*scale), c, false)
}

func (u *UI) Line(screen *ebiten.Image, x1, y1, x2, y2 float64, c color.Color, w float64) {
	scale := u.scale()

	vector.StrokeLine(screen, float32(x1*scale), float32(y1*scale), float32(x2*scale), float32(y2*scale), float32(w*scale), c, true)
}

func (u *UI) Circe(screen *ebiten.Image, cx, cy, r float64, c color.Color) {
	scale := u.scale()
	vector.FillCircle(screen, float32(cx*scale), float32(cy*scale), float32(r*scale), c, true)

}
