package game

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type SongSelectScreen struct {
	game  *Game
	back  MenuButton
	songs []MenuButton
}

func NewSongSelectScreen(g *Game) *SongSelectScreen {
	songs, err := LoadSongs()
	if err != nil {
		fmt.Println("Не удалось загрузить песни:", err)
		songs = []Song{}
	}

	var buttons []MenuButton
	for i, s := range songs {
		song := s
		y := 180 + i*72
		buttons = append(buttons, MenuButton{
			label: song.Label,
			rect:  image.Rect(280, y, 680, y+54),
			action: func() Screen {
				return NewGameScreen(g, song.Label, song.File)
			},
		})
	}

	return &SongSelectScreen{
		game: g,
		back: MenuButton{
			label: "Назад",
			rect:  image.Rect(50, 475, 200, 525),
			action: func() Screen {
				return NewMenuScreen(g)
			},
		},
		songs: buttons,
	}
}

func (s *SongSelectScreen) Update() (Screen, error) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		lx, ly := s.game.ui.Cursor()
		pt := image.Pt(lx, ly)

		if pt.In(s.back.rect) {
			return s.back.action(), nil
		}

		for _, song := range s.songs {
			if pt.In(song.rect) {
				return song.action(), nil
			}
		}
	}

	return nil, nil
}

func (s *SongSelectScreen) Draw(screen *ebiten.Image) {
	s.game.ui.Text(screen, "Выбор песни", 360, 72, 24, color.White)

	for _, song := range s.songs {
		s.game.ui.Button(screen, song)
	}

	s.game.ui.Button(screen, s.back)
}
