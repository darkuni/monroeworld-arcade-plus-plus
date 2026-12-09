package shell

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// drawAchievements is the panel right of the preview: the selected game's
// set, earned ones first, with the totals on top.
func (s *Shell) drawAchievements(dst *ebiten.Image) {
	x0, y0 := float64(achX), float64(bezelY)
	w, h := float64(achW), float64(achBot-bezelY)
	rect(dst, x0, y0, w, h, colAside)
	vector.StrokeRect(dst, float32(x0)+0.5, float32(y0)+0.5, float32(w)-1, float32(h)-1, 1, colLine, false)
	s.text(dst, s.pixel, "ACHIEVEMENTS", x0+16, y0+18, 10, colYellow, text.AlignStart)

	v := s.achView(s.sel)
	if v.list == nil {
		s.text(dst, s.sans, "No set for this game yet.", x0+16, y0+52, 15, colDim, text.AlignStart)
		s.text(dst, s.sans, "It's on the list.", x0+16, y0+74, 15, colDim, text.AlignStart)
		return
	}
	s.text(dst, s.sans, fmt.Sprintf("%d / %d", v.n, v.total), x0+16, y0+40, 18, colText, text.AlignStart)
	s.text(dst, s.sans, fmt.Sprintf("%d / %d pts", v.pts, v.all), x0+w-16, y0+43, 14, colDim, text.AlignEnd)
	bar := w - 32
	rect(dst, x0+16, y0+70, bar, 6, colLine)
	if v.all > 0 {
		rect(dst, x0+16, y0+70, bar*float64(v.pts)/float64(v.all), 6, colYellow)
	}
	top := y0 + 88
	if s.ach.Disabled {
		s.text(dst, s.sans, "Achievements are off (Options)", x0+16, top, 13, colRed, text.AlignStart)
		top += 22
	}

	clip := dst.SubImage(image.Rect(int(x0)+1, int(top), int(x0+w)-1, achBot-1)).(*ebiten.Image)
	y := top
	const rowH = 44.0
	locked := color.RGBA{0x6c, 0x6c, 0x74, 0xff}
	for _, d := range v.list {
		_, got := v.got[d.ID]
		tc, dc, pc := color.Color(colText), color.Color(colDim), color.Color(colYellow)
		if !got {
			tc, dc, pc = locked, color.RGBA{0x55, 0x55, 0x5c, 0xff}, locked
		}
		// badge: a filled diamond when earned, an outline when not
		cx, cy := float32(x0+26), float32(y+15)
		var p vector.Path
		p.MoveTo(cx, cy-8)
		p.LineTo(cx+8, cy)
		p.LineTo(cx, cy+8)
		p.LineTo(cx-8, cy)
		p.Close()
		if got {
			vs, is := p.AppendVerticesAndIndicesForFilling(nil, nil)
			for i := range vs {
				vs[i].ColorR, vs[i].ColorG, vs[i].ColorB, vs[i].ColorA = 1, 0.8, 0.2, 1
			}
			clip.DrawTriangles(vs, is, whitePixel(), &ebiten.DrawTrianglesOptions{AntiAlias: true})
		} else {
			vs, is := p.AppendVerticesAndIndicesForStroke(nil, nil, &vector.StrokeOptions{Width: 1.5})
			for i := range vs {
				vs[i].ColorR, vs[i].ColorG, vs[i].ColorB, vs[i].ColorA = 0.42, 0.42, 0.45, 1
			}
			clip.DrawTriangles(vs, is, whitePixel(), &ebiten.DrawTrianglesOptions{AntiAlias: true})
		}
		s.text(clip, s.sans, s.fit(d.Title, 15, w-88), x0+44, y, 15, tc, text.AlignStart)
		s.text(clip, s.sans, fmt.Sprint(d.Points), x0+w-16, y+1, 14, pc, text.AlignEnd)
		s.text(clip, s.sans, s.fit(d.Desc, 12, w-60), x0+44, y+19, 12, dc, text.AlignStart)
		y += rowH
	}
}

// fit shortens str with "..." until it's at most maxW wide at size.
func (s *Shell) fit(str string, size, maxW float64) string {
	face := &text.GoTextFace{Source: s.sans, Size: size}
	if w, _ := text.Measure(str, face, 0); w <= maxW {
		return str
	}
	r := []rune(str)
	for len(r) > 0 {
		r = r[:len(r)-1]
		if w, _ := text.Measure(string(r)+"...", face, 0); w <= maxW {
			break
		}
	}
	return string(r) + "..."
}
