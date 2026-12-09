package shell

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Settings are Arcade++'s own, kept for every game.
type Settings struct {
	Fullscreen bool `json:"fullscreen"`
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
