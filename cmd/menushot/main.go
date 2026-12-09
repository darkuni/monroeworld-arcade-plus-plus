// menushot saves PNGs of the Arcade++ menu, for checking the layout without
// a window to look at: menushot out.png [game index] [frames] [play|options]
package main

import (
	"image"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/darkuni/monroeworld-arcade-plus-plus/internal/shell"
)

type shot struct {
	s     *shell.Shell
	n, at int
	out   string
	done  bool
}

func (g *shot) Update() error {
	if g.done {
		return ebiten.Termination
	}
	g.n++
	return g.s.Update()
}

func (g *shot) Draw(screen *ebiten.Image) {
	g.s.Draw(screen)
	if g.n >= g.at && !g.done {
		b := screen.Bounds()
		img := image.NewRGBA(b)
		screen.ReadPixels(img.Pix)
		f, err := os.Create(g.out)
		if err != nil {
			log.Fatal(err)
		}
		png.Encode(f, img)
		f.Close()
		g.done = true
	}
}

func (g *shot) Layout(w, h int) (int, int) { return g.s.Layout(w, h) }

func main() {
	out := "menu.png"
	sel, at := 0, 90
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	if len(os.Args) > 2 {
		sel, _ = strconv.Atoi(os.Args[2])
	}
	if len(os.Args) > 3 {
		at, _ = strconv.Atoi(os.Args[3])
	}
	s := shell.New()
	s.Select(sel)
	if len(os.Args) > 4 {
		switch os.Args[4] {
		case "play":
			s.Play()
		case "options":
			s.Options()
		}
	}
	ebiten.SetWindowSize(shell.W, shell.H)
	if err := ebiten.RunGame(&shot{s: s, at: at, out: out}); err != nil {
		log.Fatal(err)
	}
}
