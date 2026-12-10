// Package shell is the MonroeWorld's Arcade++ front end: the cabinet menu,
// and the host that runs a chosen game in the same window.
package shell

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"log"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The menu canvas: the Steam Deck's screen, scaled to fit anything else.
const (
	W = 1280
	H = 800
)

// SampleRate is the one audio rate every game renders at.
const SampleRate = 48000

var (
	colBG      = color.RGBA{0x11, 0x11, 0x13, 0xff}
	colAside   = color.RGBA{0x18, 0x18, 0x1b, 0xff}
	colFoot    = color.RGBA{0x0c, 0x0c, 0x0e, 0xff}
	colSelRow  = color.RGBA{0x24, 0x24, 0x2a, 0xff}
	colMarquee = color.RGBA{0x1c, 0x1c, 0x20, 0xff}
	colLine    = color.RGBA{0x2a, 0x2a, 0x30, 0xff}
	colYellow  = color.RGBA{0xff, 0xcc, 0x33, 0xff}
	colText    = color.RGBA{0xed, 0xed, 0xef, 0xff}
	colDim     = color.RGBA{0xa6, 0xa6, 0xae, 0xff}
	colGreen   = color.RGBA{0x7b, 0xe3, 0xa0, 0xff}
	colRed     = color.RGBA{0xff, 0x6b, 0x7a, 0xff}
	colScreen  = color.RGBA{0x05, 0x05, 0x07, 0xff}
)

// Layout of the menu, from the chosen mockup (B - Cabinet).
const (
	asideW  = 380
	headH   = 101 // header incl. the 3 px yellow rule
	footH   = 44
	listTop = headH + 8
	listBot = H - footH - 8
	rowH    = 54
	secH    = 39
	mainX   = asideW + 40
	mainW   = W - mainX - 40
	marqY   = 36
	marqH   = 64
	bezelY  = marqY + marqH + 18
	bezelW  = 500 // the preview, left of the achievements panel
	bezelH  = 300
	metaY   = bezelY + bezelH + 24
	achX    = mainX + bezelW + 20
	achW    = mainW - bezelW - 20
	achBot  = H - footH - 20
)

// Shell is the whole program as an ebiten.Game.
type Shell struct {
	ctx     *audio.Context
	sel     int
	nav     nav
	running Machine
	pixel   *text.GoTextFaceSource
	sans    *text.GoTextFaceSource
	msg     string
	msgT    int
	frames  int
	roms    [][]string // ROM sets found per game, nil if none
	confirm bool       // the running game asked to leave: "return to menu?"
	errMsg  string     // why the selected game wouldn't start
	errGame int
	prev    *preview
	scroll  float64 // list scroll, px
	rows    []listRow
	set     Settings
	music   *music
	moveSfx *audio.Player
	lastSel int
	opts    *options // the Options page, while open
	ach     achFile  // achievement progress, re-read now and then
	achT0   int      // frame the shown game was picked (the list's scroll starts there)
}

// listRow is a section header (game < 0) or a game, at y in list space.
type listRow struct {
	game int
	sec  Section
	y, h float64
}

// New makes the shell and its one audio context.
func New() *Shell {
	pix, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.PressStart2P_ttf))
	if err != nil {
		log.Fatal(err)
	}
	sans, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.MPlus1pRegular_ttf))
	if err != nil {
		log.Fatal(err)
	}
	ctx := audio.NewContext(SampleRate)
	s := &Shell{ctx: ctx, pixel: pix, sans: sans, prev: newPreview(ctx), set: LoadSettings(), ach: loadAch()}
	s.music = startMusic(ctx)
	s.moveSfx = moveSound(ctx)
	s.scanROMs()
	y := 0.0
	sec := Section(-1)
	for i, g := range Games {
		if g.Section != sec {
			sec = g.Section
			s.rows = append(s.rows, listRow{game: -1, sec: sec, y: y, h: secH})
			y += secH
		}
		s.rows = append(s.rows, listRow{game: i, y: y, h: rowH})
		y += rowH
	}
	return s
}

func (s *Shell) scanROMs() {
	s.roms = make([][]string, len(Games))
	for i, g := range Games {
		for _, z := range g.ROMSets() {
			if p := FindROM(z); p != "" {
				s.roms[i] = append(s.roms[i], p)
			}
		}
	}
}

// Fullscreen is the saved full-screen setting, for the window at start-up.
func (s *Shell) Fullscreen() bool { return s.set.Fullscreen }

// keepFullscreen saves the full-screen state whenever it changes, whoever
// changed it (the menu, or a game's own F11 or settings menu).
func (s *Shell) keepFullscreen() {
	if fs := ebiten.IsFullscreen(); fs != s.set.Fullscreen {
		s.set.Fullscreen = fs
		s.set.save()
	}
}

func (s *Shell) Update() error {
	s.frames++
	defer s.keepFullscreen()
	if s.running != nil {
		if s.confirm {
			// the game is paused under the prompt
			yes, no := s.nav.confirmInput()
			switch {
			case yes:
				s.running.Close()
				s.running = nil
				s.confirm = false
				s.nav.swallow()
				ebiten.SetCursorMode(ebiten.CursorModeVisible)
				s.music.resume()
				s.ach = loadAch()
			case no:
				s.confirm = false
			}
			return nil
		}
		if leaveCombo() {
			// Select + Start on a pad: the same "return to menu?" as Esc
			// (checked before the game runs, so it never sees that Start)
			s.confirm = true
			s.nav.swallow()
			return nil
		}
		err := s.running.Update()
		if err == ebiten.Termination {
			// Esc on the game's title screen: ask before leaving it
			s.confirm = true
			s.nav.swallow()
			return nil
		}
		return err
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF5) {
		s.scanROMs()
		s.prev.forget()
		s.say("ROMS AND MEDIA RESCANNED")
	}
	if s.frames%120 == 0 {
		s.ach = loadAch() // a standalone build may have earned something
	}
	in := s.nav.poll()
	if s.opts != nil {
		s.updateOptions(in)
		lv := s.set.musicLevel()
		if s.set.NoMusic {
			lv = 0
		}
		s.music.level(lv)
		return nil
	}
	if in.options {
		s.openOptions()
		s.moveSfx.Rewind()
		s.moveSfx.Play()
		return nil
	}
	switch {
	case in.up:
		s.sel = (s.sel + len(Games) - 1) % len(Games)
	case in.down:
		s.sel = (s.sel + 1) % len(Games)
	}
	s.mouse()
	if in.fullscreen {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
		if ebiten.IsFullscreen() {
			s.say("FULL SCREEN: ON")
		} else {
			s.say("FULL SCREEN: OFF")
		}
	}
	if in.music {
		s.set.NoMusic = !s.set.NoMusic
		s.set.save()
		if s.set.NoMusic {
			s.say("MUSIC: OFF")
		} else {
			s.say("MUSIC: ON")
		}
	}
	if in.louder || in.quieter {
		lv := int(s.set.musicLevel()*100 + 0.5)
		if in.louder {
			lv = min(100, lv+10)
		} else {
			lv = max(10, lv-10)
		}
		s.set.MusicLevel, s.set.NoMusic = lv, false
		s.set.save()
		s.say(fmt.Sprintf("MUSIC VOLUME: %d%%", lv))
	}
	if in.quit {
		return ebiten.Termination
	}
	if in.play {
		s.launch(false)
	} else if in.original {
		s.launch(true)
	}
	if s.sel != s.lastSel {
		s.lastSel = s.sel
		s.achT0 = s.frames
		s.moveSfx.Rewind()
		s.moveSfx.Play()
	}
	if s.running == nil {
		s.prev.sel(s.sel)
		s.prev.update()
		// the music steps aside while a preview video plays its sound
		lv := s.set.musicLevel()
		if s.set.NoMusic || s.prev.sounding() {
			lv = 0
		}
		s.music.level(lv)
	}
	s.followSel()
	return nil
}

// mouse: the wheel moves the selection, a click selects, a click on the
// selected game plays it.
func (s *Shell) mouse() {
	if _, dy := ebiten.Wheel(); dy > 0 {
		s.sel = (s.sel + len(Games) - 1) % len(Games)
	} else if dy < 0 {
		s.sel = (s.sel + 1) % len(Games)
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	mx, my := ebiten.CursorPosition()
	if mx >= asideW || my < listTop || my >= listBot {
		return
	}
	ly := float64(my-listTop) + s.scroll
	for _, r := range s.rows {
		if r.game >= 0 && ly >= r.y && ly < r.y+r.h {
			if r.game == s.sel {
				s.launch(false)
			} else {
				s.sel = r.game
			}
		}
	}
}

// followSel scrolls the list so the selected game is in view.
func (s *Shell) followSel() {
	view := float64(listBot - listTop)
	for i, r := range s.rows {
		if r.game != s.sel {
			continue
		}
		top := r.y
		if i > 0 && s.rows[i-1].game < 0 {
			top = s.rows[i-1].y // keep a section's header in view with its first game
		}
		target := s.scroll
		if top < target {
			target = top
		}
		if r.y+r.h > target+view {
			target = r.y + r.h - view
		}
		s.scroll += (target - s.scroll) * 0.35
		if d := target - s.scroll; d > -0.5 && d < 0.5 {
			s.scroll = target
		}
	}
}

func (s *Shell) say(m string) { s.msg, s.msgT = m, 180 }

func (s *Shell) launch(classic bool) {
	g := Games[s.sel]
	if g.New == nil {
		s.say(g.Name + " IS COMING SOON")
		return
	}
	if len(s.roms[s.sel]) == 0 {
		s.scanROMs()
		if len(s.roms[s.sel]) == 0 {
			s.say("PUT " + strings.ToUpper(g.ROMZip) + " IN THE ROMS FOLDER")
			return
		}
	}
	m, err := g.New(s.roms[s.sel], s.ctx, classic)
	if err != nil {
		s.errMsg, s.errGame = fmt.Sprint(err), s.sel
		s.say("COULDN'T START " + g.Name)
		return
	}
	s.errMsg = ""
	s.prev.stop()
	s.music.pause()
	s.running = m
}

func (s *Shell) Layout(ow, oh int) (int, int) {
	if s.running != nil {
		return s.running.Layout(ow, oh)
	}
	return W, H
}

func (s *Shell) Draw(screen *ebiten.Image) {
	if s.running != nil {
		s.running.Draw(screen)
		if s.confirm {
			s.drawConfirm(screen)
		}
		return
	}
	screen.Fill(colBG)
	s.drawAside(screen)
	if s.opts != nil {
		s.drawOptions(screen)
		return
	}
	s.drawMain(screen)
	s.drawAchievements(screen)
}

func (s *Shell) text(dst *ebiten.Image, src *text.GoTextFaceSource, str string, x, y, size float64, c color.Color, align text.Align) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	op.PrimaryAlign = align
	text.Draw(dst, str, &text.GoTextFace{Source: src, Size: size}, op)
}

func rect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	vector.DrawFilledRect(dst, float32(x), float32(y), float32(w), float32(h), c, false)
}

func (s *Shell) drawAside(dst *ebiten.Image) {
	rect(dst, 0, 0, asideW, H, colAside)
	s.text(dst, s.pixel, "MONROEWORLD'S", 26, 30, 10, colDim, text.AlignStart)
	s.text(dst, s.pixel, "ARCADE++", 26, 52, 24, colYellow, text.AlignStart)
	rect(dst, 0, headH-3, asideW, 3, colYellow)

	list := dst.SubImage(image.Rect(0, listTop, asideW, listBot)).(*ebiten.Image)
	for _, r := range s.rows {
		y := float64(listTop) + r.y - s.scroll
		if y+r.h < listTop || y > listBot {
			continue
		}
		if r.game < 0 {
			s.text(list, s.pixel, r.sec.String(), 26, y+20, 9, colDim, text.AlignStart)
			continue
		}
		g := Games[r.game]
		c := color.Color(colText)
		if r.game == s.sel {
			rect(list, 0, y, asideW, r.h, colSelRow)
			c = colYellow
			var p vector.Path
			p.MoveTo(18, float32(y+21))
			p.LineTo(28, float32(y+27))
			p.LineTo(18, float32(y+33))
			p.Close()
			vs, is := p.AppendVerticesAndIndicesForFilling(nil, nil)
			for i := range vs {
				vs[i].ColorR, vs[i].ColorG, vs[i].ColorB, vs[i].ColorA = 1, 0.8, 0.2, 1
			}
			list.DrawTriangles(vs, is, whitePixel(), &ebiten.DrawTrianglesOptions{AntiAlias: true})
		}
		s.text(list, s.pixel, g.Name, 42, y+21, 13, c, text.AlignStart)
		s.text(list, s.sans, g.Year, asideW-18, y+18, 15, colDim, text.AlignEnd)
	}

	rect(dst, 0, H-footH, asideW, footH, colFoot)
	if s.msgT > 0 {
		s.msgT--
		s.text(dst, s.pixel, s.msg, asideW/2, H-footH+17, 8, colYellow, text.AlignCenter)
		return
	}
	x := 26.0
	face := &text.GoTextFace{Source: s.sans, Size: 15}
	hints := [][2]string{{"A", "Play"}, {"X", "Original"}, {"SELECT", "Options"}, {"B", "Quit"}}
	if s.opts != nil {
		hints = [][2]string{{"A", "Change"}, {"< >", "Adjust"}, {"B", "Back"}}
	}
	for _, h := range hints {
		s.text(dst, s.sans, h[0], x, H-footH+12, 15, colYellow, text.AlignStart)
		w, _ := text.Measure(h[0], face, 0)
		x += w + 7
		s.text(dst, s.sans, h[1], x, H-footH+12, 15, colDim, text.AlignStart)
		w, _ = text.Measure(h[1], face, 0)
		x += w + 16
	}
}

var white *ebiten.Image

func whitePixel() *ebiten.Image {
	if white == nil {
		white = ebiten.NewImage(3, 3)
		white.Fill(color.White)
	}
	return white.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)
}

func (s *Shell) drawMain(dst *ebiten.Image) {
	g := Games[s.sel]

	// marquee strip
	rect(dst, mainX, marqY, mainW, marqH, colMarquee)
	rect(dst, mainX, marqY, mainW, 2, colYellow)
	rect(dst, mainX, marqY+marqH-2, mainW, 2, colYellow)
	s.text(dst, s.pixel, g.Name, mainX+mainW/2, marqY+21, 22, colYellow, text.AlignCenter)

	// bezel and screen
	rect(dst, mainX, bezelY, bezelW, bezelH, color.Black)
	vector.StrokeRect(dst, mainX+0.5, bezelY+0.5, bezelW-1, bezelH-1, 1, colLine, false)
	sx, sy, sw, sh := float64(mainX+10), float64(bezelY+10), float64(bezelW-20), float64(bezelH-20)
	rect(dst, sx, sy, sw, sh, colScreen)
	if s.errMsg != "" && s.errGame == s.sel {
		for i, line := range strings.Split(s.errMsg, "\n") {
			s.text(dst, s.sans, line, sx+16, sy+16+float64(i)*20, 14, colRed, text.AlignStart)
		}
	} else if im := s.prev.image(s.sel); im != nil {
		fw, fh := float64(im.Bounds().Dx()), float64(im.Bounds().Dy())
		k := min(sw/fw, sh/fh)
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(k, k)
		op.GeoM.Translate(sx+(sw-fw*k)/2, sy+(sh-fh*k)/2)
		dst.DrawImage(im, op)
	} else {
		s.text(dst, s.sans, "No screenshot - add media\\"+g.MediaName()+"\\snap.png", sx+sw/2, sy+sh/2-10, 13, colDim, text.AlignCenter)
	}

	// details
	colW := (bezelW - 20) / 2
	meta := [][2]string{{"YEAR", g.Year}, {"MAKER", g.Maker}, {"GENRE", g.Genre},
		{"PLAYERS", g.Players}, {"CONTROLS", g.Controls}, {"DISPLAY", g.Display}}
	for i, m := range meta {
		x := float64(mainX + (i%2)*(colW+20))
		y := float64(metaY + (i/2)*50)
		s.text(dst, s.pixel, m[0], x, y, 8, colDim, text.AlignStart)
		s.text(dst, s.sans, m[1], x, y+13, 16, colText, text.AlignStart)
	}
	ly := float64(metaY + 3*50 + 4)
	rect(dst, mainX, ly, bezelW, 1, colLine)
	s.text(dst, s.sans, "PLUS", mainX, ly+14, 15, colDim, text.AlignStart)
	s.text(dst, s.sans, g.Plus, mainX+52, ly+14, 15, colText, text.AlignStart)
	var status string
	var sc color.Color
	switch {
	case g.New == nil:
		status, sc = "COMING SOON", colDim
	case len(s.roms[s.sel]) == 0:
		status, sc = "NEEDS "+strings.ToUpper(g.ROMZip), colRed
	default:
		status, sc = "INSERT COIN", colGreen
		if (s.frames/30)%2 == 1 {
			sc = colYellow
		}
	}
	s.text(dst, s.pixel, status, mainX, ly+52, 10, sc, text.AlignStart)
}

// Select picks a game in the menu.
func (s *Shell) Select(i int) {
	if i >= 0 && i < len(Games) {
		s.sel, s.lastSel = i, i
	}
}

// Play starts the selected game, as the play button does.
func (s *Shell) Play() { s.launch(false) }

// drawConfirm puts the "return to menu?" prompt over the paused game, sized
// to whatever canvas the game draws on.
func (s *Shell) drawConfirm(dst *ebiten.Image) {
	b := dst.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	rect(dst, 0, 0, w, h, color.RGBA{0, 0, 0, 0xb0})
	big := max(8, h/18)
	small := max(6, h/40)
	bh := big*2 + small*3.5
	bw := min(w*0.9, big*20)
	bx, by := (w-bw)/2, (h-bh)/2
	rect(dst, bx, by, bw, bh, colMarquee)
	t := max(1, h/240)
	rect(dst, bx, by, bw, t*2, colYellow)
	rect(dst, bx, by+bh-t*2, bw, t*2, colYellow)
	s.text(dst, s.pixel, "RETURN TO MENU?", w/2, by+big*0.8, big, colYellow, text.AlignCenter)
	s.text(dst, s.pixel, "A / ENTER  YES      B / ESC  NO", w/2, by+big*2.2, small, colText, text.AlignCenter)
}
