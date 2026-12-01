package game

import (
	"os"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

var cyrillicFace *text.GoTextFace

func init() {
	f, err := os.Open("internal/game/assets/Circe-Regular.ttf")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	src, err := text.NewGoTextFaceSource(f)
	if err != nil {
		panic(err)
	}
	cyrillicFace = &text.GoTextFace{
		Source: src,
		Size:   14,
	}
}
