package shell

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

// The menu music: every .wav, .ogg and .mp3 in music\ next to the program,
// played one after another (shuffled after the first round) and looped.
//
// A track that ends on a decaying tail (a loop with its reverb left on, like
// a 60-second loop rendered to 61.7 s) loops at the last whole second, with
// the tail mixed over the start of what plays next, so the join is seamless.

// track is a decoded track: interleaved stereo float32 at SampleRate.
type track struct {
	name string
	pcm  []float32
	loop int // frames to the loop point; the rest is tail
}

func (t *track) frames() int { return len(t.pcm) / 2 }

// musicFiles lists the music folder's tracks, in name order.
func musicFiles() []string {
	for _, d := range baseDirs() {
		ents, err := os.ReadDir(filepath.Join(d, "music"))
		if err != nil {
			continue
		}
		var out []string
		for _, e := range ents {
			switch strings.ToLower(filepath.Ext(e.Name())) {
			case ".wav", ".ogg", ".mp3":
				out = append(out, filepath.Join(d, "music", e.Name()))
			}
		}
		if len(out) > 0 {
			sort.Strings(out)
			return out
		}
	}
	return nil
}

func loadTrack(path string) (*track, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var pcm []float32
	switch strings.ToLower(filepath.Ext(path)) {
	case ".wav":
		pcm, err = decodeWAV(data)
	case ".ogg":
		var s *vorbis.Stream
		if s, err = vorbis.DecodeWithSampleRate(SampleRate, bytes.NewReader(data)); err == nil {
			pcm, err = readS16(s)
		}
	case ".mp3":
		var s *mp3.Stream
		if s, err = mp3.DecodeWithSampleRate(SampleRate, bytes.NewReader(data)); err == nil {
			pcm, err = readS16(s)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	if len(pcm) < 2*SampleRate/10 {
		return nil, fmt.Errorf("%s: too short", filepath.Base(path))
	}
	t := &track{name: filepath.Base(path), pcm: pcm}
	t.loop = loopPoint(pcm)
	return t, nil
}

// readS16 reads a 16-bit stereo stream to the end.
func readS16(r io.Reader) ([]float32, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	out := make([]float32, len(b)/2)
	for i := range out {
		out[i] = float32(int16(binary.LittleEndian.Uint16(b[2*i:]))) / 32768
	}
	return out, nil
}

// decodeWAV reads PCM (8, 16, 24 or 32-bit) or float WAV, mono or stereo,
// resampling to SampleRate if it differs.
func decodeWAV(b []byte) ([]float32, error) {
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return nil, errors.New("not a WAV file")
	}
	var format, chans, bits int
	var rate int
	var data []byte
	for p := 12; p+8 <= len(b); {
		id, size := string(b[p:p+4]), int(binary.LittleEndian.Uint32(b[p+4:]))
		body := b[p+8 : min(len(b), p+8+size)]
		switch id {
		case "fmt ":
			if len(body) < 16 {
				return nil, errors.New("bad fmt chunk")
			}
			format = int(binary.LittleEndian.Uint16(body))
			chans = int(binary.LittleEndian.Uint16(body[2:]))
			rate = int(binary.LittleEndian.Uint32(body[4:]))
			bits = int(binary.LittleEndian.Uint16(body[14:]))
			if format == 0xfffe && len(body) >= 26 { // WAVE_FORMAT_EXTENSIBLE
				format = int(binary.LittleEndian.Uint16(body[24:]))
			}
		case "data":
			data = body
		}
		p += 8 + size + size&1
	}
	if data == nil || chans < 1 || chans > 2 || rate <= 0 {
		return nil, errors.New("unsupported WAV layout")
	}
	bps := bits / 8
	var sample func([]byte) float32
	switch {
	case format == 1 && bits == 8:
		sample = func(s []byte) float32 { return (float32(s[0]) - 128) / 128 }
	case format == 1 && bits == 16:
		sample = func(s []byte) float32 { return float32(int16(binary.LittleEndian.Uint16(s))) / 32768 }
	case format == 1 && bits == 24:
		sample = func(s []byte) float32 {
			return float32(int32(uint32(s[0])<<8|uint32(s[1])<<16|uint32(s[2])<<24)>>8) / 8388608
		}
	case format == 1 && bits == 32:
		sample = func(s []byte) float32 { return float32(int32(binary.LittleEndian.Uint32(s))) / 2147483648 }
	case format == 3 && bits == 32:
		sample = func(s []byte) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(s)) }
	default:
		return nil, fmt.Errorf("unsupported WAV format %d, %d-bit", format, bits)
	}
	n := len(data) / (bps * chans)
	pcm := make([]float32, 2*n)
	for i := 0; i < n; i++ {
		f := data[i*bps*chans:]
		l := sample(f)
		r := l
		if chans == 2 {
			r = sample(f[bps:])
		}
		pcm[2*i], pcm[2*i+1] = l, r
	}
	if rate != SampleRate {
		pcm = resample(pcm, rate, SampleRate)
	}
	return pcm, nil
}

// resample converts interleaved stereo with linear interpolation.
func resample(in []float32, from, to int) []float32 {
	n := len(in) / 2
	m := int(int64(n) * int64(to) / int64(from))
	out := make([]float32, 2*m)
	step := float64(from) / float64(to)
	for i := 0; i < m; i++ {
		p := float64(i) * step
		j := int(p)
		t := float32(p - float64(j))
		k := min(j+1, n-1)
		out[2*i] = in[2*j] + (in[2*k]-in[2*j])*t
		out[2*i+1] = in[2*j+1] + (in[2*k+1]-in[2*j+1])*t
	}
	return out
}

// loopPoint finds where the track loops: the earliest whole second, in the
// last 3 s, after which everything left is a tail at least 12 dB quieter
// than the music before it; the end if there is none.
func loopPoint(pcm []float32) int {
	n := len(pcm) / 2
	for sec := max(SampleRate, (n-3*SampleRate+SampleRate-1)/SampleRate*SampleRate); sec < n; sec += SampleRate {
		if rms(pcm[2*sec:]) < rms(pcm[:2*sec])/4 { // -12 dB
			return sec
		}
	}
	return n
}

func rms(s []float32) float64 {
	if len(s) == 0 {
		return 0
	}
	var sum float64
	for _, v := range s {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum / float64(len(s)))
}

// jukebox plays the tracks as one endless stream.
type jukebox struct {
	mu     sync.Mutex
	tracks []*track
	order  []int
	at     int       // index into order
	pos    int       // frame in the current track
	tail   []float32 // the previous track's tail, still sounding
	tailAt int
	gain   float32 // current level (follows target smoothly)
	target float32
}

func (j *jukebox) next() {
	j.at++
	if j.at >= len(j.order) {
		j.at = 0
		if len(j.order) > 2 {
			last := j.order[len(j.order)-1]
			rand.Shuffle(len(j.order), func(a, b int) { j.order[a], j.order[b] = j.order[b], j.order[a] })
			if j.order[0] == last { // no track twice in a row
				j.order[0], j.order[1] = j.order[1], j.order[0]
			}
		}
	}
}

// Read implements the player's float32 stereo stream.
func (j *jukebox) Read(buf []byte) (int, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	frames := len(buf) / 8
	for i := 0; i < frames; i++ {
		t := j.tracks[j.order[j.at]]
		l, r := t.pcm[2*j.pos], t.pcm[2*j.pos+1]
		if j.tailAt < len(j.tail)/2 {
			l += j.tail[2*j.tailAt]
			r += j.tail[2*j.tailAt+1]
			j.tailAt++
		}
		j.pos++
		if j.pos >= t.loop {
			j.tail, j.tailAt = t.pcm[2*t.loop:], 0
			j.pos = 0
			j.next()
		}
		// about 0.4 s to fade fully in or out
		j.gain += (j.target - j.gain) / 4800
		binary.LittleEndian.PutUint32(buf[8*i:], math.Float32bits(l*j.gain))
		binary.LittleEndian.PutUint32(buf[8*i+4:], math.Float32bits(r*j.gain))
	}
	return frames * 8, nil
}

func (j *jukebox) setTarget(v float32) {
	j.mu.Lock()
	j.target = v
	j.mu.Unlock()
}

// music owns the jukebox's player.
type music struct {
	j      *jukebox
	player *audio.Player
}

// startMusic loads the music folder; nil when there is none.
func startMusic(ctx *audio.Context) *music {
	var tracks []*track
	for _, f := range musicFiles() {
		if t, err := loadTrack(f); err == nil {
			tracks = append(tracks, t)
		}
	}
	if len(tracks) == 0 {
		return nil
	}
	j := &jukebox{tracks: tracks}
	for i := range tracks {
		j.order = append(j.order, i)
	}
	p, err := ctx.NewPlayerF32(j)
	if err != nil {
		return nil
	}
	p.SetBufferSize(100 * time.Millisecond)
	p.Play()
	return &music{j: j, player: p}
}

// level sets how loud the music should be (0 silences it, with a fade).
func (m *music) level(v float32) {
	if m == nil {
		return
	}
	m.j.setTarget(v)
}

// pause stops the stream (while a game runs); resume starts it again.
func (m *music) pause() {
	if m != nil {
		m.j.mu.Lock()
		m.j.gain = 0
		m.j.mu.Unlock()
		m.player.Pause()
	}
}

func (m *music) resume() {
	if m != nil && !m.player.IsPlaying() {
		m.player.Play()
	}
}
