// The MPEG-1 decoding and YCbCr shader here follow Ebitengine's video example
// (examples/video/mpegplayer.go), Copyright 2024 The Ebitengine Authors,
// Apache License 2.0.

package shell

import (
	"fmt"
	"image"
	"os"
	"time"

	"github.com/gen2brain/mpeg"
	"github.com/hajimehoshi/ebiten/v2"
)

// clip is a silent, looping MPEG-1 video for the preview screen.
type clip struct {
	f      *os.File
	mpg    *mpeg.MPEG
	ycc    *ebiten.Image
	yccBuf []byte
	frame  *ebiten.Image
	start  time.Time
	any    bool // a frame has been decoded
}

var yccShader *ebiten.Shader

func openClip(path string) (*clip, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	mpg, err := mpeg.New(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	if mpg.NumVideoStreams() == 0 || !mpg.HasHeaders() {
		f.Close()
		return nil, fmt.Errorf("%s: no MPEG-1 video", path)
	}
	mpg.SetAudioEnabled(false)
	if yccShader == nil {
		yccShader, err = ebiten.NewShader([]byte(`package main

//kage:unit pixels

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	c := imageSrc0UnsafeAt(srcPos)
	return vec4(
		c.x + 1.40200 * (c.z-0.5),
		c.x - 0.34414 * (c.y-0.5) - 0.71414 * (c.z-0.5),
		c.x + 1.77200 * (c.y-0.5),
		1,
	)
}
`))
		if err != nil {
			f.Close()
			return nil, err
		}
	}
	w, h := mpg.Width(), mpg.Height()
	return &clip{
		f: f, mpg: mpg,
		ycc:    ebiten.NewImage(w, h),
		yccBuf: make([]byte, 4*w*h),
		frame:  ebiten.NewImage(w, h),
		start:  time.Now(),
	}, nil
}

func (c *clip) close() {
	if c == nil {
		return
	}
	c.f.Close()
	c.ycc.Deallocate()
	c.frame.Deallocate()
}

// update decodes up to the frame due now, looping at the end.
func (c *clip) update() error {
	v := c.mpg.Video()
	if v.HasEnded() {
		c.mpg.Rewind()
		c.start = time.Now()
		return nil
	}
	pos := time.Since(c.start).Seconds()
	d := 1 / c.mpg.Framerate()
	var fr *mpeg.Frame
	for v.Time()+d <= pos && !v.HasEnded() {
		fr = v.Decode()
	}
	if fr == nil {
		return nil
	}
	img := fr.YCbCr()
	if img.SubsampleRatio != image.YCbCrSubsampleRatio420 {
		return fmt.Errorf("video must be 4:2:0")
	}
	w, h := c.mpg.Width(), c.mpg.Height()
	for j := 0; j < h; j++ {
		yi, ci := j*img.YStride, (j/2)*img.CStride
		ys, cbs, crs := img.Y[yi:yi+w], img.Cb[ci:ci+w/2], img.Cr[ci:ci+w/2]
		for i := 0; i < w; i++ {
			b := c.yccBuf[4*(j*w+i):]
			b[0], b[1], b[2] = ys[i], cbs[i/2], crs[i/2]
		}
	}
	c.ycc.WritePixels(c.yccBuf)
	op := &ebiten.DrawRectShaderOptions{}
	op.Images[0] = c.ycc
	op.Blend = ebiten.BlendCopy
	c.frame.DrawRectShader(w, h, yccShader, op)
	c.any = true
	return nil
}
