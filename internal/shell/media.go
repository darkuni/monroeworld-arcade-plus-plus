package shell

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
)

// videoDelay is how long a game must stay selected before its video starts,
// so scrolling through the list stays smooth.
const videoDelay = 3 * time.Second

// preview owns the still and video for the selected game.
type preview struct {
	ctx     *audio.Context
	stills  map[int]*ebiten.Image // nil entry: looked, none there
	game    int
	since   time.Time
	clip    *clip
	noVideo map[int]bool
}

func newPreview(ctx *audio.Context) *preview {
	return &preview{ctx: ctx, stills: map[int]*ebiten.Image{}, noVideo: map[int]bool{}, game: -1}
}

// sel tells the preview which game is selected.
func (p *preview) sel(i int) {
	if i == p.game {
		return
	}
	p.game, p.since = i, time.Now()
	p.clip.close()
	p.clip = nil
}

// stop drops the video, e.g. while a game runs.
func (p *preview) stop() {
	p.clip.close()
	p.clip = nil
	p.game = -1
}

func (p *preview) still(i int) *ebiten.Image {
	if im, ok := p.stills[i]; ok {
		return im
	}
	var im *ebiten.Image
	if path := FindMedia(Games[i].MediaName(), "snap.png", "snap.jpg", "snap.jpeg"); path != "" {
		if f, err := os.Open(path); err == nil {
			if src, _, err := image.Decode(f); err == nil {
				im = ebiten.NewImageFromImage(src)
			}
			f.Close()
		}
	}
	p.stills[i] = im
	return im
}

func (p *preview) update() {
	if p.game < 0 {
		return
	}
	if p.clip == nil && !p.noVideo[p.game] && time.Since(p.since) >= videoDelay {
		path := FindMedia(Games[p.game].MediaName(), "snap.mpg", "snap.mpeg")
		if path == "" {
			p.noVideo[p.game] = true
			return
		}
		c, err := openClip(path, p.ctx)
		if err != nil {
			p.noVideo[p.game] = true
			return
		}
		p.clip = c
	}
	if p.clip != nil {
		if err := p.clip.update(); err != nil {
			p.clip.close()
			p.clip = nil
			p.noVideo[p.game] = true
		}
	}
}

// image is what the screen shows now: the video once it has a frame, else
// the still, else nil.
func (p *preview) image(i int) *ebiten.Image {
	if p.clip != nil && p.clip.any && i == p.game {
		return p.clip.frame
	}
	return p.still(i)
}

// forget clears what was looked up, after a rescan.
func (p *preview) forget() {
	p.stop()
	p.stills = map[int]*ebiten.Image{}
	p.noVideo = map[int]bool{}
}

// sounding reports whether a preview video is playing its sound.
func (p *preview) sounding() bool {
	return p.clip != nil && p.clip.player != nil && p.clip.any
}
