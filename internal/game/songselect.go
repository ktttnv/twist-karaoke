package game

import (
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
	return &SongSelectScreen{
		game: g,
		back: MenuButton{
			label: "Назад",
			rect:  image.Rect(50, 475, 200, 525),
			action: func() Screen {
				return NewMenuScreen(g)
			},
		},
		songs: []MenuButton{
			{
				label: "Песня 1",
				rect:  image.Rect(280, 180, 680, 234),
				action: func() Screen {
					return NewGameScreen(g, "Песня 1")
				},
			},
			{
				label: "Песня 2",
				rect:  image.Rect(280, 252, 680, 306),
				action: func() Screen {
					return NewGameScreen(g, "Песня 2")
				},
			},
		},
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
