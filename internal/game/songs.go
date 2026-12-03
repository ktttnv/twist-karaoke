package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Song struct {
	Label string `json:"label"`
	File  string `json:"file"`
}

type SongsConfig struct {
	Songs []Song `json:"songs"`
}

func LoadSongs() ([]Song, error) {
	path := filepath.Join("internal", "game", "assets", "songs.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Read %s: %w", path, err)
	}

	var cfg SongsConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("Parse %s: %w", path, err)
	}

	return cfg.Songs, nil
}
