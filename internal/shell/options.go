package shell

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The Options page's rows.
const (
	optFullscreen = iota
	optMusic
	optVolume
	optAchievements
	optReset
	optResetHi
	optBack
	optRows
)

// options is the Options page's state while it's open.
type options struct {
	row     int
	reset   int  // which game the reset row points at; -1: all games
	arm     bool // reset pressed once: the next press resets
	armT    int
	flashT  int
	flashOn int
	// the same for the high-score reset row
	hiReset  int
	hiArm    bool
	hiArmT   int
	hiFlashT int
}

// hiChoices is every game whose high scores are saved in a file, then -1.
func hiChoices() []int {
	var c []int
	for i, g := range Games {
		if g.HiGame != "" {
			c = append(c, i)
		}
	}
	return append(c, -1)
}

// resetHiscores deletes the saved table(s): the game is back to its own
// defaults the next time it starts.
func resetHiscores(i int) {
	for k, g := range Games {
		if g.HiGame != "" && (i < 0 || i == k) {
			os.Remove(hiscorePath(g.HiGame))
		}
	}
}

func hiscorePath(game string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "monroeworld-arcadepp", "hiscores", game+".hi")
}

// resetChoices is every game with a set, then -1 for all of them.
func resetChoices() []int {
	var c []int
	for i, g := range Games {
		if g.Achievements != nil {
			c = append(c, i)
		}
	}
	return append(c, -1)
}

func (s *Shell) openOptions() {
	s.opts = &options{reset: -1, hiReset: -1}
	if Games[s.sel].Achievements != nil {
		s.opts.reset = s.sel
	}
	if Games[s.sel].HiGame != "" {
		s.opts.hiReset = s.sel
	}
	s.ach = loadAch()
}

// updateOptions runs the Options page for one frame.
func (s *Shell) updateOptions(in navState) {
	o := s.opts
	if o.armT > 0 {
		if o.armT--; o.armT == 0 {
			o.arm = false
		}
	}
	if o.flashT > 0 {
		o.flashT--
	}
	if o.hiArmT > 0 {
		if o.hiArmT--; o.hiArmT == 0 {
			o.hiArm = false
		}
	}
	if o.hiFlashT > 0 {
		o.hiFlashT--
	}
	if in.quit || in.options || (in.play && o.row == optBack) {
		s.opts = nil
		s.nav.swallow()
		return
	}
	if in.up {
		o.row = (o.row + optRows - 1) % optRows
		o.arm, o.hiArm = false, false
	}
	if in.down {
		o.row = (o.row + 1) % optRows
		o.arm, o.hiArm = false, false
	}
	step := 0
	switch {
	case in.left:
		step = -1
	case in.right:
		step = 1
	}
	toggle := in.play || step != 0
	switch o.row {
	case optFullscreen:
		if toggle {
			ebiten.SetFullscreen(!ebiten.IsFullscreen())
		}
	case optMusic:
		if toggle {
			s.set.NoMusic = !s.set.NoMusic
			s.set.save()
		}
	case optVolume:
		if step != 0 {
			lv := int(s.set.musicLevel()*100+0.5) + 10*step
			s.set.MusicLevel, s.set.NoMusic = max(10, min(100, lv)), false
			s.set.save()
		}
	case optAchievements:
		if toggle {
			_ = updateAch(func(f *achFile) { f.Disabled = !f.Disabled })
			s.ach = loadAch()
		}
	case optReset:
		if step != 0 {
			c := resetChoices()
			k := 0
			for i, v := range c {
				if v == o.reset {
					k = i
				}
			}
			o.reset = c[(k+step+len(c))%len(c)]
			o.arm = false
		}
		if in.play {
			if !o.arm {
				o.arm, o.armT = true, 300
				break
			}
			o.arm = false
			_ = updateAch(func(f *achFile) {
				if o.reset < 0 {
					f.Games = map[string]map[string]string{}
				} else {
					delete(f.Games, Games[o.reset].AchGame)
				}
			})
			s.ach = loadAch()
			o.flashT, o.flashOn = 180, o.reset
		}
	case optResetHi:
		if step != 0 {
			c := hiChoices()
			k := 0
			for i, v := range c {
				if v == o.hiReset {
					k = i
				}
			}
			o.hiReset = c[(k+step+len(c))%len(c)]
			o.hiArm = false
		}
		if in.play {
			if !o.hiArm {
				o.hiArm, o.hiArmT = true, 300
				break
			}
			o.hiArm = false
			resetHiscores(o.hiReset)
			o.hiFlashT = 180
		}
	}
	if step != 0 || in.up || in.down {
		s.moveSfx.Rewind()
		s.moveSfx.Play()
	}
}

func onOff(b bool) string {
	if b {
		return "ON"
	}
	return "OFF"
}

// drawOptions draws the Options page over the main area.
func (s *Shell) drawOptions(dst *ebiten.Image) {
	o := s.opts
	x0, y0 := float64(mainX), float64(marqY)
	w, h := float64(mainW), float64(H-footH-20-marqY)
	rect(dst, x0, y0, w, h, colMarquee)
	rect(dst, x0, y0, w, 2, colYellow)
	s.text(dst, s.pixel, "OPTIONS", x0+28, y0+28, 20, colYellow, text.AlignStart)

	resetName := "ALL GAMES"
	if o.reset >= 0 {
		resetName = Games[o.reset].Name
	}
	resetHint := "A: reset"
	switch {
	case o.arm:
		resetHint = "A again: erase for good"
	case o.flashT > 0:
		resetHint = "Done"
	}
	hiName := "ALL GAMES"
	if o.hiReset >= 0 {
		hiName = Games[o.hiReset].Name
	}
	hiHint := "A: reset"
	switch {
	case o.hiArm:
		hiHint = "A again: erase for good"
	case o.hiFlashT > 0:
		hiHint = "Done"
	}
	rows := []struct{ label, value, hint string }{
		{"Full screen", onOff(ebiten.IsFullscreen()), ""},
		{"Menu music", onOff(!s.set.NoMusic), ""},
		{"Music volume", fmt.Sprintf("%d%%", int(s.set.musicLevel()*100+0.5)), ""},
		{"Achievements", onOff(!s.ach.Disabled), "Off: games don't award anything"},
		{"Reset achievements", resetName, resetHint},
		{"Reset high scores", hiName, hiHint},
		{"Back", "", ""},
	}
	y := y0 + 84
	for i, r := range rows {
		sel := i == o.row
		if sel {
			rect(dst, x0+16, y-8, w-32, 40, colSelRow)
			rect(dst, x0+16, y-8, 4, 40, colYellow)
		}
		c := color.Color(colText)
		if sel {
			c = colYellow
		}
		s.text(dst, s.sans, r.label, x0+40, y, 19, c, text.AlignStart)
		if r.value != "" {
			vx := x0 + 360
			s.text(dst, s.pixel, r.value, vx+130, y+5, 11, colText, text.AlignCenter)
			if sel {
				s.text(dst, s.pixel, "<", vx, y+5, 11, colYellow, text.AlignStart)
				s.text(dst, s.pixel, ">", vx+252, y+5, 11, colYellow, text.AlignStart)
			}
		}
		if r.hint != "" {
			hc := color.Color(colDim)
			if i == optReset && o.arm || i == optResetHi && o.hiArm {
				hc = colRed
			} else if i == optReset && o.flashT > 0 || i == optResetHi && o.hiFlashT > 0 {
				hc = colGreen
			}
			s.text(dst, s.sans, r.hint, x0+w-36, y+2, 14, hc, text.AlignEnd)
		}
		y += 46
	}

	// RetroAchievements: laid out, not live yet
	by := y + 18
	rect(dst, x0+16, by, w-32, 1, colLine)
	by += 22
	s.text(dst, s.pixel, "RETROACHIEVEMENTS", x0+40, by, 11, colDim, text.AlignStart)
	s.text(dst, s.pixel, "COMING SOON", x0+w-36, by, 9, colDim, text.AlignEnd)
	by += 34
	gray := color.RGBA{0x55, 0x55, 0x5c, 0xff}
	box := color.RGBA{0x16, 0x16, 0x19, 0xff}
	for _, f := range []string{"Username", "Password"} {
		s.text(dst, s.sans, f, x0+40, by+6, 17, gray, text.AlignStart)
		rect(dst, x0+190, by, 360, 34, box)
		vector.StrokeRect(dst, float32(x0+190)+0.5, float32(by)+0.5, 359, 33, 1, colLine, false)
		by += 46
	}
	rect(dst, x0+190, by, 120, 34, box)
	vector.StrokeRect(dst, float32(x0+190)+0.5, float32(by)+0.5, 119, 33, 1, colLine, false)
	s.text(dst, s.sans, "Log in", x0+250, by+7, 16, gray, text.AlignCenter)
	by += 52
	s.text(dst, s.sans, "Arcade++ keeps its own achievements for now. Signing in to RetroAchievements", x0+40, by, 14, gray, text.AlignStart)
	s.text(dst, s.sans, "comes once these ports have official sets there.", x0+40, by+20, 14, gray, text.AlignStart)
}

// Options opens the Options page, as Select / Tab does.
func (s *Shell) Options() { s.openOptions() }
