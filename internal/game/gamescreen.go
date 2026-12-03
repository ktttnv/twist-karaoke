package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	ballRadius      = 20.0
	gameMinY        = 65.0
	gameMaxY        = 400.0
	gameMinX        = 50.0
	gameMaxX        = 910.0
	gameBorderWidth = 1.0
	ballX           = (gameMinX + gameMaxX) / 2
	ballMinY        = gameMinY + gameBorderWidth + ballRadius
	ballMaxY        = gameMaxY - gameBorderWidth - ballRadius
)

type GameScreen struct {
	game      *Game
	songLabel string
	back      MenuButton
	ballY     float64
}

func NewGameScreen(g *Game, songLabel string) *GameScreen {
	return &GameScreen{
		game:      g,
		songLabel: songLabel,
		back: MenuButton{
			label: "Назад",
			rect:  image.Rect(50, 475, 200, 525),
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

	vol := float64(gs.game.capture.SmoothedRMS())

	max := 0.4
	if vol > max {
		vol = max
	}

	vol /= max

	gs.ballY = ballMaxY - vol*(ballMaxY-ballMinY)

	return nil, nil
}

func (gs *GameScreen) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{20, 25, 40, 255})
	gs.game.ui.Text(screen, fmt.Sprintf("Песня: %s", gs.songLabel), gameMinX, 20, 24, color.White)

	gs.game.ui.Line(screen, gameMinX, gameMinY, gameMaxX, gameMinY, color.White, gameBorderWidth)
	gs.game.ui.Line(screen, gameMinX, gameMaxY, gameMaxX, gameMaxY, color.White, gameBorderWidth)

	gs.game.ui.Circe(screen, ballX, gs.ballY, ballRadius, color.RGBA{255, 50, 50, 255})

	gs.game.ui.Text(screen, "ЗДЕСЬ БУДЕТ ТЕКСТ ПЕСНИ", gameMinX, 430, 20, color.White)

	gs.game.ui.Button(screen, gs.back)
}
