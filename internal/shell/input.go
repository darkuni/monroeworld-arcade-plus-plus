package shell

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// navState is one frame of menu input, keyboard and every gamepad merged.
type navState struct {
	up, down, ok, back bool
}

// nav turns held directions into presses with key repeat.
type nav struct {
	held     [2]int // frames up / down have been held
	prevOK   bool
	prevBack bool
}

func (n *nav) poll() navState {
	var up, down, ok, back bool
	k := ebiten.IsKeyPressed
	up = k(ebiten.KeyUp) || k(ebiten.KeyW)
	down = k(ebiten.KeyDown) || k(ebiten.KeyS)
	okNow := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		inpututil.IsKeyJustPressed(ebiten.KeyZ)
	backNow := inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	var padOK, padBack bool
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		b := func(btn ebiten.StandardGamepadButton) bool { return ebiten.IsStandardGamepadButtonPressed(id, btn) }
		y := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
		up = up || b(ebiten.StandardGamepadButtonLeftTop) || y < -0.5
		down = down || b(ebiten.StandardGamepadButtonLeftBottom) || y > 0.5
		padOK = padOK || b(ebiten.StandardGamepadButtonRightBottom) || b(ebiten.StandardGamepadButtonCenterRight)
		padBack = padBack || b(ebiten.StandardGamepadButtonRightRight)
	}
	ok = okNow || (padOK && !n.prevOK)
	back = backNow || (padBack && !n.prevBack)
	n.prevOK, n.prevBack = padOK, padBack
	return navState{up: n.repeat(0, up), down: n.repeat(1, down), ok: ok, back: back}
}

// repeat fires on the first frame, then after 18 frames every 5.
func (n *nav) repeat(i int, on bool) bool {
	if !on {
		n.held[i] = 0
		return false
	}
	n.held[i]++
	h := n.held[i]
	return h == 1 || (h > 18 && (h-18)%5 == 0)
}
