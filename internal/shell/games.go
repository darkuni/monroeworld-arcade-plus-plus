package shell

import (
	"strings"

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
	Name     string
	Year     string
	Maker    string
	Genre    string
	Players  string
	Controls string
	Display  string
	Plus     string
	ROMZip   string
	Section  Section
	// New starts the game (classic: the original picture, no extras); nil
	// until the port is wired into Arcade++.
	New func(romPath string, ctx *audio.Context, classic bool) (Machine, error)
}

// MediaName is the folder under media\ that holds the game's still and video:
// the ROM set's name, e.g. media\timeplt.
func (e Entry) MediaName() string { return strings.TrimSuffix(e.ROMZip, ".zip") }

// Games is the collection, in menu order.
var Games = []Entry{
	{Name: "TIME PILOT+", Year: "1982", Maker: "Konami", Genre: "Shooter", Players: "1-2 alternating",
		Controls: "8-way joystick, 1 button", Display: "Raster, widescreen", Plus: "Side-panel stats, records, DIP switches",
		ROMZip: "timeplt.zip", Section: Raster,
		New: func(rom string, ctx *audio.Context, classic bool) (Machine, error) {
			return timepilot.New(timepilot.Options{ROMPath: rom, Audio: ctx, Embedded: true, Classic: classic})
		}},
	{Name: "BURGER TIME+", Year: "1982", Maker: "Data East", Genre: "Platform", Players: "1-2 alternating",
		Controls: "4-way joystick, pepper", Display: "Raster, widescreen", Plus: "Enemy tally, burger progress, best drop",
		ROMZip: "btime.zip", Section: Raster},
	{Name: "ZOO KEEPER+", Year: "1982", Maker: "Taito", Genre: "Action", Players: "1-2 alternating",
		Controls: "Joystick, jump button", Display: "Raster, widescreen", Plus: "Animals captured, best jump",
		ROMZip: "zookeep.zip", Section: Raster},
	{Name: "MR. DO!+", Year: "1982", Maker: "Universal", Genre: "Maze", Players: "1-2 alternating",
		Controls: "4-way joystick, 1 button", Display: "Raster, widescreen", Plus: "On-screen DIP switches, both secrets",
		ROMZip: "mrdo.zip", Section: Raster},
	{Name: "GYRUSS++", Year: "1983", Maker: "Konami", Genre: "Shooter", Players: "1-2 alternating",
		Controls: "8-way joystick, 1 button", Display: "Raster, widescreen", Plus: "Roland drum samples, stats",
		ROMZip: "gyruss.zip", Section: Raster},
	{Name: "STAR TREK", Year: "1982", Maker: "Sega", Genre: "Space combat", Players: "1",
		Controls: "Spinner, 4 buttons", Display: "Color vector", Plus: "True-luminance vector look",
		ROMZip: "startrek.zip", Section: Vector},
	{Name: "STAR WARS", Year: "1983", Maker: "Atari", Genre: "Rail shooter", Players: "1",
		Controls: "Flight yoke", Display: "Color vector", Plus: "True-luminance vector look",
		ROMZip: "starwars.zip", Section: Vector},
}
