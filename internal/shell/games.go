package shell

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"

	timepilot "github.com/darkuni/time-pilot-arcade-landscape-recomp/cabinet"
)

// Machine is a running game. Update returns ebiten.Termination when the
// player quits it, which brings the menu back.
type Machine interface {
	ebiten.Game
	Close()
}

// Section groups the games in the menu.
type Section int

const (
	Raster Section = iota
	Vector
)

func (s Section) String() string {
	if s == Vector {
		return "VECTOR"
	}
	return "RASTER"
}

// Entry is one cabinet in the collection.
type Entry struct {
	Name    string
	Year    string
	Maker   string
	ROMZip  string
	Section Section
	// New starts the game; nil until the port is wired into Arcade++.
	New func(romPath string, ctx *audio.Context) (Machine, error)
}

// Games is the collection, in menu order.
var Games = []Entry{
	{Name: "TIME PILOT+", Year: "1982", Maker: "KONAMI", ROMZip: "timeplt.zip", Section: Raster,
		New: func(rom string, ctx *audio.Context) (Machine, error) {
			return timepilot.New(timepilot.Options{ROMPath: rom, Audio: ctx, Embedded: true})
		}},
	{Name: "BURGER TIME+", Year: "1982", Maker: "DATA EAST", ROMZip: "btime.zip", Section: Raster},
	{Name: "ZOO KEEPER+", Year: "1982", Maker: "TAITO", ROMZip: "zookeep.zip", Section: Raster},
	{Name: "MR. DO!+", Year: "1982", Maker: "UNIVERSAL", ROMZip: "mrdo.zip", Section: Raster},
	{Name: "GYRUSS++", Year: "1983", Maker: "KONAMI", ROMZip: "gyruss.zip", Section: Raster},
	{Name: "STAR TREK", Year: "1982", Maker: "SEGA", ROMZip: "startrek.zip", Section: Vector},
	{Name: "STAR WARS", Year: "1983", Maker: "ATARI", ROMZip: "starwars.zip", Section: Vector},
}
