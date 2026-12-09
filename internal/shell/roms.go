package shell

import (
	"os"
	"path/filepath"
)

// ROMDirs are the folders searched for ROM zips: roms\ next to the program,
// the program's own folder, then the same two under the working folder.
func ROMDirs() []string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		dirs = append(dirs, filepath.Join(d, "roms"), d)
	}
	return append(dirs, "roms", ".")
}

// FindROM returns the path of a ROM zip, or "" when it isn't there.
func FindROM(zip string) string {
	for _, d := range ROMDirs() {
		p := filepath.Join(d, zip)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}
