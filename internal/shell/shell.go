// Package shell is the MonroeWorld's Arcade++ front end: the cabinet menu,
// and the host that runs a chosen game in the same window.
package shell

import (
	"bytes"
	"fmt"
	"image/color"
	"log"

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
	colBG     = color.RGBA{10, 8, 20, 255}
	colPanel  = color.RGBA{24, 20, 44, 255}
	colSel    = color.RGBA{255, 196, 0, 255}
	colText   = color.RGBA{230, 230, 240, 255}
	colDim    = color.RGBA{110, 106, 140, 255}
	colRed    = color.RGBA{255, 70, 90, 255}
	colGreen  = color.RGBA{90, 230, 120, 255}
	colAccent = color.RGBA{80, 170, 255, 255}
)

// Shell is the whole program as an ebiten.Game.
type Shell struct {
	ctx     *audio.Context
	sel     int
	nav     nav
	running Machine
	face    *text.GoTextFaceSource
	msg     string
	msgT    int
	frames  int
	roms    []string // found ROM path per game, "" if missing
}

// New makes the shell and its one audio context.
func New() *Shell {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.PressStart2P_ttf))
	if err != nil {
		log.Fatal(err)
	}
	s := &Shell{ctx: audio.NewContext(SampleRate), face: src}
	s.scanROMs()
	return s
}

func (s *Shell) scanROMs() {
	s.roms = make([]string, len(Games))
	for i, g := range Games {
		s.roms[i] = FindROM(g.ROMZip)
	}
}

func (s *Shell) Update() error {
	s.frames++
	if s.running != nil {
		err := s.running.Update()
		if err == ebiten.Termination {
			s.running.Close()
			s.running = nil
			s.nav = nav{prevOK: true, prevBack: true} // don't act on buttons still held
			return nil
		}
		return err
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF5) {
		s.scanROMs()
		s.say("ROMS RESCANNED")
	}
	in := s.nav.poll()
	switch {
	case in.up:
		s.sel = (s.sel + len(Games) - 1) % len(Games)
	case in.down:
		s.sel = (s.sel + 1) % len(Games)
	}
	if in.back {
		return ebiten.Termination
	}
	if in.ok {
		s.launch()
	}
	return nil
}

func (s *Shell) say(m string) { s.msg, s.msgT = m, 180 }

func (s *Shell) launch() {
	g := Games[s.sel]
	switch {
	case g.New == nil:
		s.say(g.Name + " IS COMING SOON")
	case s.roms[s.sel] == "":
		s.scanROMs()
		if s.roms[s.sel] == "" {
			s.say("PUT " + g.ROMZip + " IN THE ROMS FOLDER")
			return
		}
		s.launch()
	default:
		m, err := g.New(s.roms[s.sel], s.ctx)
		if err != nil {
			s.say(fmt.Sprint(err))
			return
		}
		s.running = m
	}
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
		return
	}
	screen.Fill(colBG)
	s.drawTitle(screen)
	s.drawList(screen)
	s.drawCard(screen)
	s.drawFooter(screen)
}

func (s *Shell) text(dst *ebiten.Image, str string, x, y, size float64, c color.Color, align text.Align) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	op.PrimaryAlign = align
	text.Draw(dst, str, &text.GoTextFace{Source: s.face, Size: size}, op)
}

func (s *Shell) drawTitle(dst *ebiten.Image) {
	vector.DrawFilledRect(dst, 0, 0, W, 96, colPanel, false)
	vector.DrawFilledRect(dst, 0, 96, W, 4, colSel, false)
	s.text(dst, "MONROEWORLD'S", W/2, 18, 18, colAccent, text.AlignCenter)
	s.text(dst, "ARCADE++", W/2, 46, 36, colSel, text.AlignCenter)
}

const (
	listX = 40
	listY = 130
	rowH  = 64
	listW = 500
)

func (s *Shell) drawList(dst *ebiten.Image) {
	y := float64(listY)
	sec := Section(-1)
	for i, g := range Games {
		if g.Section != sec {
			sec = g.Section
			s.text(dst, sec.String(), listX, y, 14, colDim, text.AlignStart)
			y += 28
		}
		if i == s.sel {
			pulse := uint8(160 + 60*((s.frames/20)%2))
			vector.DrawFilledRect(dst, listX-12, float32(y)-10, listW, rowH-8, colPanel, false)
			vector.StrokeRect(dst, listX-12, float32(y)-10, listW, rowH-8, 3, color.RGBA{255, pulse, 0, 255}, false)
		}
		c := colText
		if g.New == nil {
			c = colDim
		}
		s.text(dst, g.Name, listX, y, 22, c, text.AlignStart)
		s.text(dst, g.Year+"  "+g.Maker, listX, y+28, 12, colDim, text.AlignStart)
		y += rowH
	}
}

func (s *Shell) drawCard(dst *ebiten.Image) {
	g := Games[s.sel]
	x, y := float32(580), float32(130)
	w, h := float32(W-580-40), float32(540)
	vector.DrawFilledRect(dst, x, y, w, h, colPanel, false)
	vector.StrokeRect(dst, x, y, w, h, 2, colDim, false)
	// the screen: live attract mode goes here
	sx, sy, sw, sh := x+30, y+30, w-60, float32(330)
	vector.DrawFilledRect(dst, sx, sy, sw, sh, color.Black, false)
	vector.StrokeRect(dst, sx, sy, sw, sh, 2, colAccent, false)
	if (s.frames/30)%2 == 0 {
		s.text(dst, "INSERT COIN", float64(sx+sw/2), float64(sy+sh/2-8), 16, colSel, text.AlignCenter)
	}
	ty := float64(sy + sh + 30)
	s.text(dst, g.Name, float64(x+30), ty, 24, colText, text.AlignStart)
	s.text(dst, g.Maker+" - "+g.Year+" - "+g.Section.String(), float64(x+30), ty+40, 12, colDim, text.AlignStart)
	var status string
	var sc color.Color
	switch {
	case g.New == nil:
		status, sc = "COMING SOON TO ARCADE++", colDim
	case s.roms[s.sel] == "":
		status, sc = "ROM MISSING: "+g.ROMZip, colRed
	default:
		status, sc = "READY - PRESS START", colGreen
	}
	s.text(dst, status, float64(x+30), ty+80, 14, sc, text.AlignStart)
}

func (s *Shell) drawFooter(dst *ebiten.Image) {
	vector.DrawFilledRect(dst, 0, H-56, W, 56, colPanel, false)
	if s.msgT > 0 {
		s.msgT--
		s.text(dst, s.msg, W/2, H-36, 14, colSel, text.AlignCenter)
		return
	}
	s.text(dst, "UP/DOWN SELECT   ENTER/A PLAY   ESC QUIT   F11 FULL SCREEN   F5 RESCAN ROMS", W/2, H-36, 11, colDim, text.AlignCenter)
}
