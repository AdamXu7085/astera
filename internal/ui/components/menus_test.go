package components

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A menu's shadow is the hover lift's faint pool, never the drawn
// menu's concentrated ring: light ink on a dark menu takes the dark
// alpha, dark ink on a light one the light.
func TestMenuShadowAlphaFollowsInk(t *testing.T) {
	if got := menuShadowAlpha(ui.RGB(30, 41, 59)); got != liftAlpha {
		t.Fatalf("dark ink shadow alpha = %v, want %v", got, liftAlpha)
	}
	if got := menuShadowAlpha(ui.RGB(226, 232, 240)); got != liftAlphaDark {
		t.Fatalf("light ink shadow alpha = %v, want %v", got, liftAlphaDark)
	}
	if liftAlpha >= 0.18 {
		t.Fatalf("lift alpha %v is no softer than the ring it replaces", liftAlpha)
	}
}
