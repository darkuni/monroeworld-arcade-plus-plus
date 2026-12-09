package shell

import (
	"encoding/binary"
	"math"
	"os"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// sfxVolume is the menu sound effects' level.
const sfxVolume = 0.45

// moveSound is the blip for changing games: sounds\move.wav next to the
// program if there is one, else a built-in 8-bit chirp.
func moveSound(ctx *audio.Context) *audio.Player {
	pcm := chirp()
	for _, d := range baseDirs() {
		if b, err := os.ReadFile(d + string(os.PathSeparator) + "sounds" + string(os.PathSeparator) + "move.wav"); err == nil {
			if p, err := decodeWAV(b); err == nil && len(p) > 0 {
				pcm = p
				break
			}
		}
	}
	buf := make([]byte, 4*len(pcm))
	for i, v := range pcm {
		binary.LittleEndian.PutUint32(buf[4*i:], math.Float32bits(v))
	}
	p := ctx.NewPlayerF32FromBytes(buf)
	p.SetVolume(sfxVolume)
	return p
}

// chirp is the built-in move sound: two quick square-wave notes a fifth
// apart (E6, B6) with a falling pulse width, and a softer echo of them.
func chirp() []float32 {
	const sr = SampleRate
	notes := []struct{ hz, dur float64 }{{1318.5, 0.028}, {1975.5, 0.040}}
	var dry []float32
	for _, n := range notes {
		count := int(n.dur * sr)
		for i := 0; i < count; i++ {
			t := float64(i) / sr
			phase := math.Mod(t*n.hz, 1)
			duty := 0.5 - 0.375*float64(i)/float64(count) // 50% -> 12.5%: brightens as it goes
			v := -1.0
			if phase < duty {
				v = 1
			}
			env := math.Exp(-t * 28)                  // quick decay
			env *= math.Min(1, float64(i)/(0.002*sr)) // 2 ms attack: no click
			dry = append(dry, float32(v*env*0.5))
		}
	}
	// echo 55 ms later at a third of the level, then a 3 ms fade out
	delay := int(0.055 * sr)
	out := make([]float32, len(dry)+delay)
	copy(out, dry)
	for i, v := range dry {
		out[i+delay] += v * 0.33
	}
	fade := int(0.003 * sr)
	for i := 0; i < fade; i++ {
		out[len(out)-1-i] *= float32(i) / float32(fade)
	}
	st := make([]float32, 2*len(out))
	for i, v := range out {
		st[2*i], st[2*i+1] = v, v
	}
	return st
}
