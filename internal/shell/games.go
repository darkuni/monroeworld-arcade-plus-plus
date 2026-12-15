package shell

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"

	bwidow "github.com/darkuni/blackwidow-arcade-recomp/cabinet"
	burgertime "github.com/darkuni/burgertime-arcade-landscape-recomp/cabinet"
	brubber "github.com/darkuni/burnin-rubber-arcade-recomp/cabinet"
	gorf "github.com/darkuni/gorf-arcade-recomp/cabinet"
	gyruss "github.com/darkuni/gryruss-plus-plus-port/cabinet"
	jackal "github.com/darkuni/jackal-arcade-recomp/cabinet"
	kicker "github.com/darkuni/kicker-arcade-recomp/cabinet"
	ladybug "github.com/darkuni/ladybug-arcade-recomp/cabinet"
	mrdo "github.com/darkuni/mrdo-arcade/cabinet"
	phoenix "github.com/darkuni/phoenix-arcade-recomp/cabinet"
	pooyan "github.com/darkuni/pooyan-arcade-recomp/cabinet"
	shollow "github.com/darkuni/satans-hollow-arcade-recomp/cabinet"
	scramble "github.com/darkuni/scramble-arcade-recomp/cabinet"
	sinistar "github.com/darkuni/sinistar-arcade-recomp/cabinet"
	startrek "github.com/darkuni/star-trek-arcade-recomp/cabinet"
	starwars "github.com/darkuni/starwars-arcade-recomp/cabinet"
	tacscan "github.com/darkuni/tacscan-arcade-recomp/cabinet"
	timepilot "github.com/darkuni/time-pilot-arcade-landscape-recomp/cabinet"
	zookeeper "github.com/darkuni/zookeeper-arcade-landscape/cabinet"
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
	ROMZip   string   // the main set: named in messages, and media\<set>\
	ROMAlt   []string // other sets the game can also use or merge in
	Section  Section
	// New starts the game from the sets found (classic: the original
	// picture, no extras); nil until the port is wired into Arcade++.
	New func(roms []string, ctx *audio.Context, classic bool) (Machine, error)
	// AchGame names the game in the shared progress file; Achievements is
	// its set (nil until the port has one).
	AchGame      string
	Achievements func() []Achievement
	// HiGame names the game's saved high-score table (hiscores/<HiGame>.hi);
	// empty for games that keep theirs in battery RAM instead.
	HiGame string
}

// ROMSets is every set name the game can use, main one first.
func (e Entry) ROMSets() []string { return append([]string{e.ROMZip}, e.ROMAlt...) }

// MediaName is the folder under media\ that holds the game's still and video:
// the ROM set's name, e.g. media\timeplt.
func (e Entry) MediaName() string { return strings.TrimSuffix(e.ROMZip, ".zip") }

// Games is the collection, in menu order.
var Games = []Entry{
	{Name: "TIME PILOT+", Year: "1982", Maker: "Konami", Genre: "Shooter", Players: "1-2 alternating",
		Controls: "8-way joystick, 1 button", Display: "Raster, widescreen", Plus: "Side-panel stats, records, DIP switches",
		ROMZip: "timeplt.zip", HiGame: "timeplt", Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return timepilot.New(timepilot.Options{ROMPath: roms[0], Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: timepilot.AchievementGame, Achievements: func() []Achievement { return achDefs(timepilot.Achievements()) }},
	{Name: "BURGER TIME+", Year: "1982", Maker: "Data East", Genre: "Platform", Players: "1-2 alternating",
		Controls: "4-way joystick, pepper", Display: "Raster, widescreen", Plus: "Enemy tally, burger progress, best drop",
		ROMZip: "btime.zip", HiGame: "btime", ROMAlt: []string{"btimem.zip"}, Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return burgertime.New(burgertime.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: burgertime.AchievementGame, Achievements: func() []Achievement { return achDefs(burgertime.Achievements()) }},
	{Name: "ZOO KEEPER+", Year: "1982", Maker: "Taito", Genre: "Action", Players: "1-2 alternating",
		Controls: "Joystick, jump button", Display: "Raster, widescreen", Plus: "Animals captured, best jump",
		ROMZip: "zookeep.zip", ROMAlt: []string{"zookeeper.zip", "zookeep2.zip", "zookeep3.zip"}, Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return zookeeper.New(zookeeper.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: zookeeper.AchievementGame, Achievements: func() []Achievement { return achDefs(zookeeper.Achievements()) }},
	{Name: "MR. DO!+", Year: "1982", Maker: "Universal", Genre: "Maze", Players: "1-2 alternating",
		Controls: "4-way joystick, 1 button", Display: "Raster, widescreen", Plus: "On-screen DIP switches, both secrets",
		ROMZip: "mrdo.zip", HiGame: "mrdo", ROMAlt: []string{"mrdobl.zip"}, Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return mrdo.New(mrdo.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: mrdo.AchievementGame, Achievements: func() []Achievement { return achDefs(mrdo.Achievements()) }},
	{Name: "LADY BUG+", Year: "1981", Maker: "Universal", Genre: "Maze", Players: "1-2 alternating",
		Controls: "4-way joystick", Display: "Raster, widescreen", Plus: "Flowers, hearts, letters, multipliers",
		ROMZip: "ladybug.zip", HiGame: "ladybug", Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return ladybug.New(ladybug.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: ladybug.AchievementGame, Achievements: func() []Achievement { return achDefs(ladybug.Achievements()) }},
	{Name: "BURNIN' RUBBER+", Year: "1982", Maker: "Data East", Genre: "Driving", Players: "1-2 alternating",
		Controls: "8-way joystick, jump", Display: "Raster, widescreen", Plus: "Cars crushed, bonuses, road points",
		ROMZip: "brubber.zip", HiGame: "brubber", Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return brubber.New(brubber.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: brubber.AchievementGame, Achievements: func() []Achievement { return achDefs(brubber.Achievements()) }},
	{Name: "SATAN'S HOLLOW+", Year: "1981", Maker: "Bally Midway", Genre: "Shooter", Players: "1-2 alternating",
		Controls: "2-way joystick, fire, shield", Display: "Raster, widescreen", Plus: "Kills, kill points, bases, stats",
		ROMZip: "shollow.zip", HiGame: "shollow", Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return shollow.New(shollow.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: shollow.AchievementGame, Achievements: func() []Achievement { return achDefs(shollow.Achievements()) }},
	{Name: "SINISTAR+", Year: "1982", Maker: "Williams", Genre: "Shooter", Players: "1-2 alternating",
		Controls: "49-way joystick, fire, sinibomb", Display: "Raster, widescreen", Plus: "Speech, scanner in the side bar, stats",
		ROMZip: "sinistar.zip", HiGame: "sinistar", Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return sinistar.New(sinistar.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: sinistar.AchievementGame, Achievements: func() []Achievement { return achDefs(sinistar.Achievements()) }},
	{Name: "JACKAL+", Year: "1986", Maker: "Konami", Genre: "Run and gun", Players: "1-2 simultaneous",
		Controls: "8-way joystick, gun, grenades", Display: "Raster, widescreen", Plus: "POWs, kills, read-outs in the side bars",
		ROMZip: "jackal.zip", HiGame: "jackal", Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return jackal.New(jackal.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: jackal.AchievementGame, Achievements: func() []Achievement { return achDefs(jackal.Achievements()) }},
	{Name: "GORF+", Year: "1981", Maker: "Midway", Genre: "Shooter", Players: "1-2 alternating",
		Controls: "8-way joystick, 1 button", Display: "Raster, widescreen", Plus: "Votrax speech, missions, Flag Ships",
		ROMZip: "gorf.zip", Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return gorf.New(gorf.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: gorf.AchievementGame, Achievements: func() []Achievement { return achDefs(gorf.Achievements()) }},
	{Name: "GYRUSS++", Year: "1983", Maker: "Konami", Genre: "Shooter", Players: "1-2 alternating",
		Controls: "8-way joystick, 1 button", Display: "Raster, widescreen", Plus: "Roland drum samples, stats",
		ROMZip: "gyruss.zip", HiGame: "gyruss", ROMAlt: []string{"gyrussce.zip", "gyrussb.zip", "venus.zip"}, Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return gyruss.New(gyruss.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: gyruss.AchievementGame, Achievements: func() []Achievement { return achDefs(gyruss.Achievements()) }},
	{Name: "PHOENIX+", Year: "1980", Maker: "Amstar / Centuri", Genre: "Shooter", Players: "1-2 alternating",
		Controls: "2-way joystick, fire, shield", Display: "Raster, widescreen", Plus: "Component-level sound board, stats",
		ROMZip: "phoenix.zip", HiGame: "phoenix", Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return phoenix.New(phoenix.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: phoenix.AchievementGame, Achievements: func() []Achievement { return achDefs(phoenix.Achievements()) }},
	{Name: "SCRAMBLE+", Year: "1981", Maker: "Konami", Genre: "Shooter", Players: "1-2 alternating",
		Controls: "8-way joystick, laser, bomb", Display: "Raster, widescreen", Plus: "Lasers, bombs, targets, hit rate",
		ROMZip: "scramble.zip", HiGame: "scramble", Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return scramble.New(scramble.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: scramble.AchievementGame, Achievements: func() []Achievement { return achDefs(scramble.Achievements()) }},
	{Name: "POOYAN+", Year: "1982", Maker: "Konami", Genre: "Shooter", Players: "1-2 alternating",
		Controls: "2-way joystick, 1 button", Display: "Raster, widescreen", Plus: "Arrows, wolves, accuracy",
		ROMZip: "pooyan.zip", HiGame: "pooyan", ROMAlt: []string{"pooyans.zip"}, Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return pooyan.New(pooyan.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: pooyan.AchievementGame, Achievements: func() []Achievement { return achDefs(pooyan.Achievements()) }},
	{Name: "KICKER+", Year: "1985", Maker: "Konami", Genre: "Beat 'em up", Players: "1-2 alternating",
		Controls: "4-way joystick, kick, jump", Display: "Raster, widescreen", Plus: "Kicks, foes beaten, hit rate",
		ROMZip: "kicker.zip", HiGame: "kicker", ROMAlt: []string{"shaolins.zip"}, Section: Raster,
		New: func(roms []string, ctx *audio.Context, classic bool) (Machine, error) {
			return kicker.New(kicker.Options{ROMPaths: roms, Audio: ctx, Embedded: true, Classic: classic})
		},
		AchGame: kicker.AchievementGame, Achievements: func() []Achievement { return achDefs(kicker.Achievements()) }},
	{Name: "STAR TREK", Year: "1982", Maker: "Sega", Genre: "Space combat", Players: "1",
		Controls: "Spinner, 4 buttons", Display: "Color vector", Plus: "True-luminance vector look",
		ROMZip: "startrek.zip", HiGame: "startrek", Section: Vector,
		New: func(roms []string, ctx *audio.Context, _ bool) (Machine, error) {
			return startrek.New(startrek.Options{ROMPath: roms[0], Audio: ctx, Embedded: true})
		}},
	{Name: "BLACK WIDOW", Year: "1982", Maker: "Atari", Genre: "Shooter", Players: "1-2 alternating",
		Controls: "Twin 8-way joysticks", Display: "Color vector", Plus: "True-luminance vector look",
		ROMZip: "bwidow.zip", Section: Vector,
		New: func(roms []string, ctx *audio.Context, _ bool) (Machine, error) {
			return bwidow.New(bwidow.Options{ROMPath: roms[0], Audio: ctx, Embedded: true})
		},
		AchGame: bwidow.AchievementGame, Achievements: func() []Achievement { return achDefs(bwidow.Achievements()) }},
	{Name: "TAC/SCAN+", Year: "1982", Maker: "Sega", Genre: "Shooter", Players: "1-2 alternating",
		Controls: "Spinner, 2 buttons", Display: "Color vector", Plus: "Vector look, stats panels beside the tube",
		ROMZip: "tacscan.zip", HiGame: "tacscan", Section: Vector,
		New: func(roms []string, ctx *audio.Context, _ bool) (Machine, error) {
			return tacscan.New(tacscan.Options{ROMPath: roms[0], Audio: ctx, Embedded: true})
		},
		AchGame: tacscan.AchievementGame, Achievements: func() []Achievement { return achDefs(tacscan.Achievements()) }},
	{Name: "STAR WARS", Year: "1983", Maker: "Atari", Genre: "Rail shooter", Players: "1",
		Controls: "Flight yoke", Display: "Color vector", Plus: "True-luminance vector look",
		ROMZip: "starwars.zip", Section: Vector,
		New: func(roms []string, ctx *audio.Context, _ bool) (Machine, error) {
			return starwars.New(starwars.Options{ROMPath: roms[0], Audio: ctx, Embedded: true})
		},
		AchGame: starwars.AchievementGame, Achievements: func() []Achievement { return achDefs(starwars.Achievements()) }},
}
