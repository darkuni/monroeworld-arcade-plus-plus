package shell

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// navState is one frame of menu input, keyboard and every gamepad merged.
type navState struct {
	up, down, play, original, quit, fullscreen bool
	music, louder, quieter                     bool
	left, right, options                       bool
}

// nav turns held directions into presses with key repeat, and buttons into
// one-frame presses.
type nav struct {
	held [4]int
	prev [6]bool // gamepad play, original, quit, full screen, music, options last frame
}

func (n *nav) poll() navState {
	k := ebiten.IsKeyPressed
	jp := inpututil.IsKeyJustPressed
	up := k(ebiten.KeyUp) || k(ebiten.KeyW)
	down := k(ebiten.KeyDown) || k(ebiten.KeyS)
	left := k(ebiten.KeyLeft) || k(ebiten.KeyA)
	right := k(ebiten.KeyRight) || k(ebiten.KeyD)
	var pad [6]bool
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		b := func(btn ebiten.StandardGamepadButton) bool { return ebiten.IsStandardGamepadButtonPressed(id, btn) }
		y := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
		up = up || b(ebiten.StandardGamepadButtonLeftTop) || y < -0.5
		down = down || b(ebiten.StandardGamepadButtonLeftBottom) || y > 0.5
		x := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
		left = left || b(ebiten.StandardGamepadButtonLeftLeft) || x < -0.5
		right = right || b(ebiten.StandardGamepadButtonLeftRight) || x > 0.5
		pad[0] = pad[0] || b(ebiten.StandardGamepadButtonRightBottom) || b(ebiten.StandardGamepadButtonCenterRight)
		pad[1] = pad[1] || b(ebiten.StandardGamepadButtonRightLeft)
		pad[2] = pad[2] || b(ebiten.StandardGamepadButtonRightRight)
		pad[3] = pad[3] || b(ebiten.StandardGamepadButtonRightTop)
		pad[4] = pad[4] || b(ebiten.StandardGamepadButtonFrontTopLeft)
		pad[5] = pad[5] || b(ebiten.StandardGamepadButtonCenterLeft)
	}
	edge := func(i int) bool { return pad[i] && !n.prev[i] }
	s := navState{
		up:       n.repeat(0, up),
		down:     n.repeat(1, down),
		play:     (jp(ebiten.KeyEnter) && !ebiten.IsKeyPressed(ebiten.KeyAlt)) || jp(ebiten.KeySpace) || jp(ebiten.KeyZ) || edge(0),
		original: jp(ebiten.KeyO) || edge(1),
		quit:     jp(ebiten.KeyEscape) || edge(2),
		fullscreen: jp(ebiten.KeyF11) || (jp(ebiten.KeyEnter) && ebiten.IsKeyPressed(ebiten.KeyAlt)) ||
			edge(3),
		music:   jp(ebiten.KeyM) || edge(4),
		louder:  jp(ebiten.KeyEqual) || jp(ebiten.KeyNumpadAdd),
		quieter: jp(ebiten.KeyMinus) || jp(ebiten.KeyNumpadSubtract),
		left:    n.repeat(2, left),
		right:   n.repeat(3, right),
		options: jp(ebiten.KeyTab) || jp(ebiten.KeyF1) || edge(5),
	}
	n.prev = pad
	return s
}

// held marks every gamepad button as already down, so a button still held
// when a game ends doesn't act in the menu.
func (n *nav) swallow() { n.prev = [6]bool{true, true, true, true, true, true} }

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

// confirmInput reads the "return to menu?" prompt: Enter, Y or the pad's A
// says yes; Esc, N or the pad's B says no.
func (n *nav) confirmInput() (yes, no bool) {
	jp := inpututil.IsKeyJustPressed
	var a, b bool
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		a = a || ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonRightBottom)
		b = b || ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonRightRight)
	}
	yes = jp(ebiten.KeyEnter) || jp(ebiten.KeyNumpadEnter) || jp(ebiten.KeyY) || (a && !n.prev[0])
	no = jp(ebiten.KeyEscape) || jp(ebiten.KeyN) || jp(ebiten.KeyBackspace) || (b && !n.prev[2])
	n.prev[0], n.prev[2] = a, b
	return
}

// leaveCombo reports Select held with Start just pressed on any pad: the
// pad's way back to the menu from inside a game.
func leaveCombo() bool {
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonCenterLeft) &&
			inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonCenterRight) {
			return true
		}
	}
	return false
}
