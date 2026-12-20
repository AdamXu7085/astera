package shell

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Zoom changes the viewport and transform, not the editor's reading measure.
// At rest it must return to a full, sharp and interactive desk on large screens.
func TestDeskZoomKeepsPageLayoutAtWindowAnd6KSize(t *testing.T) {
	for _, size := range []struct {
		w, h  int
		scale float32
	}{{1260, 850, 1}, {3008, 1692, 2}} {
		t.Run(fmt.Sprint(size.w), func(t *testing.T) {
			state, library := libraryState()
			library.desk = state
			inFront(state, "7")
			state.ShowField()
			var width float32
			state.Sheet = func(c *ui.Context, page Page, frame SheetFrame) {
				width = frame.LayoutWidth
				ui.Text(c, "Zoom page body")
			}
			tester := ui.NewTester(state.View, size.w, size.h)
			tester.SetScale(size.scale)
			settle(tester)
			// The hidden desk is not built on the field. Establish the full
			// editor width once, then ensure zooming does not reflow it.
			state.ShowDesk()
			settle(tester)
			want := width
			state.ShowField()
			settle(tester)
			if want <= 0 {
				t.Fatal("page has no layout width")
			}
			state.ShowDesk()
			for range 40 {
				tester.Advance(16 * time.Millisecond)
				tester.Frame()
				if abs(width-want) > 0.5 {
					t.Fatalf("zoom changed reading width from %v to %v", want, width)
				}
			}
			settle(tester)
			if !state.OnDesk() || state.view < 0.999 {
				t.Fatal("zoom did not reach desk")
			}
			body, ok := tester.Find("Zoom page body")
			if !ok || body.X < 0 || body.X >= float32(size.w) {
				t.Fatalf("page body did not land in window: %+v", body)
			}
			state.ShowField()
			settle(tester)
			if state.OnDesk() || state.view > 0.001 {
				t.Fatal("desk did not return to field")
			}
		})
	}
}
