package shell

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Settings are Arcade++'s own, kept for every game.
type Settings struct {
	Fullscreen bool `json:"fullscreen"`
	NoMusic    bool `json:"no_music"`
	// MusicLevel is the menu music's volume in percent (0: the default, 60)
	MusicLevel int `json:"music_level"`
}

// musicLevel is the music volume as a gain.
func (s Settings) musicLevel() float32 {
	if s.MusicLevel <= 0 {
		return 0.6
	}
	return float32(s.MusicLevel) / 100
}

func settingsFile() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "monroeworld-arcadepp", "settings.json")
}

// LoadSettings reads the saved settings (defaults if there are none).
func LoadSettings() Settings {
	var s Settings
	if f := settingsFile(); f != "" {
		if d, err := os.ReadFile(f); err == nil {
			_ = json.Unmarshal(d, &s)
		}
	}
	return s
}

func (s Settings) save() {
	f := settingsFile()
	if f == "" {
		return
	}
	d, _ := json.MarshalIndent(s, "", "  ")
	_ = os.MkdirAll(filepath.Dir(f), 0o755)
	_ = os.WriteFile(f, d, 0o644)
}
