package game

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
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
	game           *Game
	songLabel      string
	songFile       string
	back           MenuButton
	ballY          float64
	music          *audio.Player
	musicFile      *os.File
	isMusicPlaying bool
}

func NewGameScreen(g *Game, songLabel, songFile string) *GameScreen {
	return &GameScreen{
		game:      g,
		songLabel: songLabel,
		songFile:  songFile,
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
	if !gs.isMusicPlaying {
		gs.isMusicPlaying = true
		if err := gs.startMusic(); err != nil {
			fmt.Println("Музыка не загрузилась:", err)
		}
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		lx, ly := gs.game.ui.Cursor()
		if image.Pt(lx, ly).In(gs.back.rect) {
			if gs.music != nil {
				gs.music.Pause()
				gs.music = nil
			}
			if gs.musicFile != nil {
				gs.musicFile.Close()
				gs.musicFile = nil
			}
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

func (gs *GameScreen) startMusic() error {
	path := filepath.Join("internal", "game", "assets", gs.songFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("Read %s: %w", path, err)
	}

	stream, err := mp3.DecodeWithSampleRate(gs.game.audioCtx.SampleRate(), bytes.NewReader(data))
	if err != nil {
		return err
	}

	loop := audio.NewInfiniteLoop(stream, stream.Length())
	player, err := gs.game.audioCtx.NewPlayer(loop)
	if err != nil {
		return err
	}

	player.Play()
	gs.music = player
	return nil
}
