package shell

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Include rasterization: headless Frame alone only records drawing commands,
// so it does not expose the cost of large transition layers and clip masks.
func BenchmarkDeskZoomPixels(b *testing.B) {
	for _, size := range []struct {
		name  string
		w, h  int
		scale float32
	}{
		{"window", 1260, 850, 1},
		{"4k", 3840, 2160, 1},
		{"retina", 2560, 1440, 2},
		{"6k", 3008, 1692, 2},
	} {
		b.Run(size.name, func(b *testing.B) {
			state, library := libraryState()
			library.desk = state
			inFront(state, "7")
			state.Sheet = func(c *ui.Context, page Page, _ SheetFrame) { ui.Text(c, "A short page of writing") }
			state.ShowField()
			tester := ui.NewTester(state.View, size.w, size.h)
			tester.SetScale(size.scale)
			state.ShowDesk()
			settle(tester)
			state.ShowField()
			settle(tester)
			tester.Image()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				state.ShowDesk()
				tester.Frame()
				for range 24 {
					tester.Advance(16 * time.Millisecond)
					tester.Frame()
					tester.Image()
				}
				b.StopTimer()
				state.ShowField()
				settle(tester)
				tester.Image()
				b.StartTimer()
			}
		})
	}
}
