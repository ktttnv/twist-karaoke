package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type GameScreen struct {
	game      *Game
	songLabel string
	back      MenuButton
}

func NewGameScreen(g *Game, songLabel string) *GameScreen {
	return &GameScreen{
		game:      g,
		songLabel: songLabel,
		back: MenuButton{
			label: "Назад",
			rect:  image.Rect(50, 460, 200, 510),
			action: func() Screen {
				return NewSongSelectScreen(g)
			},
		},
	}
}

func (gs *GameScreen) Update() (Screen, error) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		lx, ly := gs.game.ui.Cursor()
		if image.Pt(lx, ly).In(gs.back.rect) {
			return gs.back.action(), nil
		}
	}

	return nil, nil
}

func (gs *GameScreen) Draw(screen *ebiten.Image) {
	gs.game.ui.Text(screen, fmt.Sprintf("Игра: %s", gs.songLabel), 360, 180, 24, color.White)
	gs.game.ui.Button(screen, gs.back)
}
