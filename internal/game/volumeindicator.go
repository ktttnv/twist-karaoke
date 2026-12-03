package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type VolumeIndicatorScreen struct {
	game *Game
	back MenuButton
}

func NewVolumeIndicatorScreen(g *Game) *VolumeIndicatorScreen {
	return &VolumeIndicatorScreen{
		game: g,
		back: MenuButton{
			label: "Назад",
			rect:  image.Rect(50, 475, 200, 525),
			action: func() Screen {
				return NewMenuScreen(g)
			},
		},
	}
}

func (v *VolumeIndicatorScreen) Update() (Screen, error) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		lx, ly := v.game.ui.Cursor()
		if image.Pt(lx, ly).In(v.back.rect) {
			return v.back.action(), nil
		}
	}

	return nil, nil
}

func (v *VolumeIndicatorScreen) Draw(screen *ebiten.Image) {
	rawVol := v.game.capture.RMS()
	smoothVol := v.game.capture.SmoothedRMS()

	v.game.ui.VolumeBar(screen, 320, 90, 80, 405, float64(rawVol), color.RGBA{255, 100, 100, 255})
	v.game.ui.VolumeBar(screen, 560, 90, 80, 405, float64(smoothVol), color.RGBA{100, 255, 100, 255})

	v.game.ui.Text(screen, fmt.Sprintf("Volume raw: %.4f", rawVol), 320, 72, 14, color.White)
	v.game.ui.Text(screen, fmt.Sprintf("Smooth raw: %.4f", smoothVol), 560, 72, 14, color.White)

	v.game.ui.Button(screen, v.back)
}
