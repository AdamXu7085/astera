package shell

import (
	"fmt"
	"testing"
	"time"

	"github.com/caelyreth/incipit/internal/ui/components"
	"github.com/egoist/mygo/ui"
)

func TestDeskReturnHasNoLingeringTail(t *testing.T) {
	for _, size := range []struct{ w, h int }{{1260, 850}, {3008, 1692}} {
		t.Run(fmt.Sprint(size.w), func(t *testing.T) {
			state, lib := libraryState()
			lib.desk = state
			state.Sheet = func(c *ui.Context, _ Page, _ SheetFrame) { ui.Text(c, "Only visible on the writing desk") }
			state.ShowField()
			tester := ui.NewTester(state.View, size.w, size.h)
			settle(tester)
			if err := tester.Click("Chapter"); err != nil {
				t.Fatal(err)
			}
			settle(tester)
			state.returnToField()
			tester.Frame()
			last := state.view
			spring := ui.SpringOptions{Duration: components.MotionScene, Precision: 0.25 / float64(size.w)}
			frames := int(spring.SettleTime()/(16*time.Millisecond)) + 2
			for range frames {
				tester.Advance(16 * time.Millisecond)
				tester.Frame()
				if state.view > last+0.0001 || state.view < 0 {
					t.Fatalf("return reversed or overshot: %v -> %v", last, state.view)
				}
				last = state.view
			}
			if state.view != 0 {
				t.Fatalf("return still moving after deadline: %v", state.view)
			}
			if tester.HasText("Only visible on the writing desk") {
				t.Fatal("desktop thumbnail lingered after returning")
			}
			if _, ok := tester.Find("Chapter"); !ok {
				t.Fatal("source card did not return")
			}
		})
	}
}

func TestReturnHandoffStaysWithinClosingTail(t *testing.T) {
	last := float32(1)
	for _, at := range []float32{1, .5, .08, .06, .04, .02, .001, 0} {
		alpha := deskVisibility(false, at)
		if alpha > last || alpha < 0 || alpha > 1 {
			t.Fatal("return visibility must fade monotonically")
		}
		last = alpha
	}
	if last != 0 || deskVisibility(false, .5) != 1 || deskVisibility(false, .04) >= 1 {
		t.Fatal("handoff must affect only the return's tail")
	}
}

func TestReopeningDuringReturnKeepsItsCurrentPosition(t *testing.T) {
	state, lib := libraryState()
	lib.desk = state
	state.ShowField()
	tester := ui.NewTester(state.View, 1260, 850)
	settle(tester)
	if err := tester.Click("Chapter"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	state.returnToField()
	tester.Frame()
	tester.Advance(140 * time.Millisecond)
	tester.Frame()
	before := state.view
	if before <= 0 || before >= 1 {
		t.Fatalf("not in mid-return: %v", before)
	}
	state.ShowDesk()
	tester.Frame()
	if abs(state.view-before) > .0001 {
		t.Fatalf("reversing jumped: %v -> %v", before, state.view)
	}
	settle(tester)
	if state.view != 1 {
		t.Fatal("reopened desk did not settle")
	}
}

func TestOpeningRevealsOnlyAfterLeavingOriginalCard(t *testing.T) {
	for _, at := range []float32{0, .001, .01, deskOpenRevealStart} {
		if got := deskVisibility(true, at); got != 0 {
			t.Fatalf("live prose exposed at card origin: progress=%v opacity=%v", at, got)
		}
	}
	last := float32(0)
	for _, at := range []float32{.03, .06, .10, .15, .20, deskOpenRevealEnd, .5, 1} {
		got := deskVisibility(true, at)
		if got < last || got < 0 || got > 1 {
			t.Fatalf("opening must reveal monotonically: %v -> %v", last, got)
		}
		if at < deskOpenRevealEnd && (got <= 0 || got >= 1) {
			t.Fatalf("opening reveal is abrupt at %v: %v", at, got)
		}
		if at >= deskOpenRevealEnd && got != 1 {
			t.Fatalf("editor still faded after initial expansion: %v", got)
		}
		last = got
	}
}

func TestHomeStaysInPlaceAndFadesDuringDeskTransition(t *testing.T) {
	for _, size := range []stageSize{{W: 1260, H: 850}, {W: 3008, H: 1692}} {
		last := float32(0)
		for _, at := range []float32{1, .9, .75, .5, .25, .1, 0} {
			field := buildStage(size.W, size.H, at, stageRect{W: 320, H: 96}, aside).Field
			if field.Offset.X != 0 || field.Offset.Y != 0 || field.Scale != 1 {
				t.Fatalf("home moves during return at %v: %+v", at, field)
			}
			if field.Shown < last || field.Shown < 0 || field.Shown > 1 {
				t.Fatalf("home fade reverses: %v -> %v", last, field.Shown)
			}
			if at == 1 && field.Shown != 0 {
				t.Fatal("home should start covered")
			}
			if at > 0 && at < 1 && (field.Shown <= 0 || field.Shown >= 1) {
				t.Fatal("home does not gradually appear")
			}
			last = field.Shown
		}
		if last != 1 {
			t.Fatal("home did not become fully visible")
		}
	}
}

// Sample the actual animation channel, including settling, rather than only
// comparing duration constants: equal elapsed time must cover equal distance.
func TestDeskOpeningAndReturnHaveMatchingProgress(t *testing.T) {
	for _, w := range []int{1260, 3008} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			state := New()
			state.Open = []Page{{ID: "1", Column: "1", Title: "Document"}}
			tester := ui.NewTester(func(c *ui.Context) { state.viewAt(c, float32(w), true) }, w, 850)
			tester.Frame()
			state.ShowDesk()
			tester.Frame()
			var opening []float32
			for range 90 {
				tester.Advance(16 * time.Millisecond)
				tester.Frame()
				opening = append(opening, state.view)
			}
			if state.view != 1 {
				t.Fatal("opening did not settle")
			}
			state.returnToField()
			tester.Frame()
			for i, want := range opening {
				tester.Advance(16 * time.Millisecond)
				tester.Frame()
				if abs((1-state.view)-want) > 0.00001 {
					t.Fatalf("speed differs at %v: opened=%v closed=%v", time.Duration(i+1)*16*time.Millisecond, want, 1-state.view)
				}
			}
			if state.view != 0 {
				t.Fatal("return did not settle")
			}
		})
	}
}

// A fullscreen return whose first frames take longer than the whole
// scene spring to build and present must not flash straight home:
// the clock starts after the holding frame and one frame advances
// at most viewFrameMax, however long it took.
func TestDeskReturnLongFirstFrameDoesNotSkipAnimation(t *testing.T) {
	state, lib := libraryState()
	lib.desk = state
	state.ShowField()
	tester := ui.NewTester(state.View, 3008, 1692)
	settle(tester)
	if err := tester.Click("Chapter"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if state.view != 1 {
		t.Fatalf("desk did not settle open: %v", state.view)
	}
	state.returnToField()
	tester.Frame() // holding frame: field builds beneath the veil
	if state.view != 1 {
		t.Fatalf("return moved on its holding frame: %v", state.view)
	}
	// The slow fullscreen frame: Advance steps frame by frame, so
	// backdate the spring's clock to make one frame span it all.
	state.viewLast = state.viewLast.Add(-600 * time.Millisecond)
	tester.Frame()
	if state.view <= 0.85 || state.view >= 1 {
		t.Fatalf("long first frame swallowed the shrink: %v", state.view)
	}
	settle(tester)
	if state.view != 0 {
		t.Fatalf("return did not settle after long frame: %v", state.view)
	}
	if _, ok := tester.Find("Chapter"); !ok {
		t.Fatal("source card did not return")
	}
}
