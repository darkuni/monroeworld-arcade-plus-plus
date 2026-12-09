package shell

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// navState is one frame of menu input, keyboard and every gamepad merged.
type navState struct {
	up, down, play, original, quit bool
}

// nav turns held directions into presses with key repeat, and buttons into
// one-frame presses.
type nav struct {
	held [2]int
	prev [3]bool // gamepad play, original, quit last frame
}

func (n *nav) poll() navState {
	k := ebiten.IsKeyPressed
	jp := inpututil.IsKeyJustPressed
	up := k(ebiten.KeyUp) || k(ebiten.KeyW)
	down := k(ebiten.KeyDown) || k(ebiten.KeyS)
	var pad [3]bool
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		b := func(btn ebiten.StandardGamepadButton) bool { return ebiten.IsStandardGamepadButtonPressed(id, btn) }
		y := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
		up = up || b(ebiten.StandardGamepadButtonLeftTop) || y < -0.5
		down = down || b(ebiten.StandardGamepadButtonLeftBottom) || y > 0.5
		pad[0] = pad[0] || b(ebiten.StandardGamepadButtonRightBottom) || b(ebiten.StandardGamepadButtonCenterRight)
		pad[1] = pad[1] || b(ebiten.StandardGamepadButtonRightLeft)
		pad[2] = pad[2] || b(ebiten.StandardGamepadButtonRightRight)
	}
	edge := func(i int) bool { return pad[i] && !n.prev[i] }
	s := navState{
		up:       n.repeat(0, up),
		down:     n.repeat(1, down),
		play:     jp(ebiten.KeyEnter) || jp(ebiten.KeySpace) || jp(ebiten.KeyZ) || edge(0),
		original: jp(ebiten.KeyO) || edge(1),
		quit:     jp(ebiten.KeyEscape) || edge(2),
	}
	n.prev = pad
	return s
}

// held marks every gamepad button as already down, so a button still held
// when a game ends doesn't act in the menu.
func (n *nav) swallow() { n.prev = [3]bool{true, true, true} }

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
