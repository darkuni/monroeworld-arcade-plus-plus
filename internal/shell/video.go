// The MPEG-1 decoding, YCbCr shader and audio clock here follow Ebitengine's
// video example (examples/video/mpegplayer.go), Copyright 2024 The
// Ebitengine Authors, Apache License 2.0.

package shell

import (
	"fmt"
	"image"
	"math"
	"os"
	"sync"
	"time"

	"github.com/gen2brain/mpeg"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
)

// clipVolume is the preview sound's level against the games' (1 = full).
const clipVolume = 0.7

// clip is a looping MPEG-1 video for the preview screen. Its sound plays
// when it has MPEG-1 audio (MP2) at the shell's rate, in stereo; otherwise
// it is silent and runs on the wall clock.
type clip struct {
	f      *os.File
	mpg    *mpeg.MPEG
	ycc    *ebiten.Image
	yccBuf []byte
	frame  *ebiten.Image
	any    bool // a frame has been decoded

	mu     sync.Mutex // mpg is used by the game loop and the audio thread
	player *audio.Player
	start  time.Time     // silent clips: when this loop began
	base   time.Duration // clips with sound: player position when this loop began
}

var yccShader *ebiten.Shader

func openClip(path string, ctx *audio.Context) (*clip, error) {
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
	c := &clip{
		f: f, mpg: mpg,
		ycc:    ebiten.NewImage(w, h),
		yccBuf: make([]byte, 4*w*h),
		frame:  ebiten.NewImage(w, h),
		start:  time.Now(),
	}
	if ctx != nil && mpg.NumAudioStreams() > 0 && mpg.Channels() == 2 && mpg.Samplerate() == ctx.SampleRate() {
		mpg.SetAudioFormat(mpeg.AudioF32N)
		if p, err := ctx.NewPlayerF32(&clipAudio{c: c}); err == nil {
			p.SetVolume(clipVolume)
			p.SetBufferSize(60 * time.Millisecond)
			c.player = p
			// Play takes the audio lock, which Read below also needs
			go p.Play()
		}
	}
	if c.player == nil {
		mpg.SetAudioEnabled(false)
	}
	return c, nil
}

func (c *clip) close() {
	if c == nil {
		return
	}
	if c.player != nil {
		c.player.Pause()
		_ = c.player.Close()
	}
	c.mu.Lock()
	c.f.Close()
	c.mu.Unlock()
	c.ycc.Deallocate()
	c.frame.Deallocate()
}

// now is the time into the current loop.
func (c *clip) now() float64 {
	if c.player != nil {
		return (c.player.Position() - c.base).Seconds()
	}
	return time.Since(c.start).Seconds()
}

// update decodes up to the frame due now, looping at the end.
func (c *clip) update() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := c.mpg.Video()
	if v.HasEnded() {
		c.mpg.Rewind()
		c.start = time.Now()
		if c.player != nil {
			c.base = c.player.Position()
		}
		return nil
	}
	pos := c.now()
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

// clipAudio streams the clip's sound as float32 stereo. When the sound runs
// out before the picture it plays silence until the loop starts again, so
// the player (and with it the clock) never stops.
type clipAudio struct {
	c    *clip
	left []byte
}

func (a *clipAudio) Read(buf []byte) (int, error) {
	a.c.mu.Lock()
	defer a.c.mu.Unlock()
	n := copy(buf, a.left)
	a.left = a.left[n:]
	au := a.c.mpg.Audio()
	for n < len(buf) && !au.HasEnded() {
		s := au.Decode()
		if s == nil {
			break
		}
		bs := make([]byte, 4*len(s.Interleaved))
		for i, v := range s.Interleaved {
			u := math.Float32bits(v)
			bs[4*i], bs[4*i+1], bs[4*i+2], bs[4*i+3] = byte(u), byte(u>>8), byte(u>>16), byte(u>>24)
		}
		m := copy(buf[n:], bs)
		n += m
		a.left = append(a.left, bs[m:]...)
	}
	n -= n % 8
	for n < len(buf)-len(buf)%8 {
		buf[n] = 0 // silence until the loop restarts
		n++
	}
	return n, nil
}
