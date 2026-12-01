package game

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type MenuScreen struct {
	game    *Game
	buttons []MenuButton
}

type MenuButton struct {
	label  string
	rect   image.Rectangle
	action func() Screen
}

func NewMenuScreen(g *Game) *MenuScreen {
	return &MenuScreen{
		game: g,
		buttons: []MenuButton{
			{
				label: "Начать играть",
				rect:  image.Rect(380, 180, 580, 225),
				action: func() Screen {
					return NewSongSelectScreen(g)
				},
			},
			{
				label: "Индикатор громкости",
				rect:  image.Rect(380, 243, 580, 288),
				action: func() Screen {
					return NewVolumeIndicatorScreen(g)
				},
			},
		},
	}
}

func (m *MenuScreen) Update() (Screen, error) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		lx, ly := m.game.ui.Cursor()
		for _, b := range m.buttons {
			if image.Pt(lx, ly).In(b.rect) {
				return b.action(), nil
			}
		}
	}

	return nil, nil
}

func (m *MenuScreen) Draw(screen *ebiten.Image) {
	for _, b := range m.buttons {
		m.game.ui.Button(screen, b)
	}
}
