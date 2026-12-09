package shell

import (
	"os"
	"path/filepath"
)

// baseDirs are where the roms and media folders are looked for: next to the
// program, then the working folder.
func baseDirs() []string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(exe))
	}
	return append(dirs, ".")
}

// FindROM returns the path of a ROM zip in roms\ (or loose next to the
// program), or "" when it isn't there.
func FindROM(zip string) string {
	for _, d := range baseDirs() {
		for _, p := range []string{filepath.Join(d, "roms", zip), filepath.Join(d, zip)} {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}

// FindMedia returns the first of names found in media\<game>\, or "".
func FindMedia(game string, names ...string) string {
	for _, d := range baseDirs() {
		for _, n := range names {
			p := filepath.Join(d, "media", game, n)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}
