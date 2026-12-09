// MonroeWorld's Arcade++ — Shane Monroe's native arcade ports in one cabinet.
//
// ROM zips go in a roms folder next to the program (or next to it directly).
// None of the manufacturers' data is bundled.
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/darkuni/monroeworld-arcade-plus-plus/internal/shell"
)

func main() {
	ebiten.SetWindowTitle("MonroeWorld's Arcade++")
	ebiten.SetWindowSize(shell.W, shell.H)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(60)
	s := shell.New()
	ebiten.SetFullscreen(s.Fullscreen())
	if err := ebiten.RunGame(s); err != nil {
		log.Fatal(err)
	}
}
