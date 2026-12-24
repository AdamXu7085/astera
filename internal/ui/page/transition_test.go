package page

import (
	"strings"
	"testing"
	"time"

	"github.com/caelyreth/incipit/internal/editor/vocab"
	"github.com/egoist/mygo/ui"
)

func TestLongPageTransitionFreezesAndResumes(t *testing.T) {
	el := newElement(t)
	el.Editor.Do(vocab.Paste{Text: strings.Repeat("长文渲染与缩放测试。Long document with **bold** and *italic* text.\n\n", 300)}, time.Unix(100, 0))
	el.Editor.Do(vocab.Move{Unit: vocab.ToPageEdge, Dir: vocab.Backward}, time.Unix(101, 0))
	el.Transition = true
	tt := ui.NewTester(el.View, 3008, 1692)
	tt.SetScale(2)
	tt.Frame()
	pixels := tt.Image() // Exercise rasterization, not only view recording.
	// Count contrast against the page ground, not darkness: the
	// default page is light now, and a dark ground would count
	// itself as ink.
	ground := el.Theme.Surface.Page
	abs := func(v int) int {
		if v < 0 {
			return -v
		}
		return v
	}
	ink := 0
	for y := 0; y < pixels.Bounds().Dy(); y += 4 {
		for x := 0; x < pixels.Bounds().Dx(); x += 4 {
			px := pixels.RGBAAt(x, y)
			diff := abs(int(px.R)-int(ground.R)) + abs(int(px.G)-int(ground.G)) + abs(int(px.B)-int(ground.B))
			if px.A > 200 && diff > 60 {
				ink++
			}
		}
	}
	if ink < 100 {
		t.Fatal("snapshot has no visible prose")
	}
	shot := el.snapshot
	if shot == nil {
		t.Fatal("no transition snapshot")
	}
	w, h := shot.canvas.Size()
	if w > transitionPixels || h > transitionPixels {
		t.Fatalf("unbounded texture: %dx%d", w, h)
	}
	if len(el.Editor.layout.units) < 300 {
		t.Fatal("fixture is not a long document")
	}
	layouts, builds := el.Editor.relayouts, el.builds
	for range 24 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		if el.snapshot != shot || el.Editor.relayouts != layouts || el.builds != builds {
			t.Fatal("transition rebuilt the snapshot or live editor")
		}
	}
	tt.Image() // Stored glyphs remain valid across frames.
	el.Transition = false
	tt.Frame()
	tt.Image()
	if el.snapshot != nil || el.builds <= builds {
		t.Fatal("live editor did not resume")
	}
	el.Editor.Do(vocab.Type{Text: "Resumed"}, time.Unix(102, 0))
	tt.Frame()
	if el.Editor.relayouts <= layouts {
		t.Fatal("editor no longer responds to edits")
	}
	// A new departure must capture current content, not reuse the old bitmap.
	el.Transition = true
	tt.Frame()
	if el.snapshot == nil || el.snapshot == shot {
		t.Fatal("reused stale snapshot")
	}
}

func TestTransitionRecapturesAfterResize(t *testing.T) {
	el := newElement(t)
	el.Transition = true
	width := float32(900)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Width(width).Height(600).Children(func() { el.View(c) })
	}, 1200, 800)
	tt.Frame()
	old := el.snapshot
	width = 1100
	tt.Frame()
	if el.snapshot == nil || el.snapshot == old || el.snapshot.width != width {
		t.Fatal("snapshot did not follow viewport resize")
	}
}

// Compare the old live editor + scaled cache path with a frozen page,
// including pixel rendering at the user's 6K display dimensions. This is a
// software-renderer regression benchmark, not a measurement of native GPU FPS.
func BenchmarkLongPageZoomPixels(b *testing.B) {
	for _, frozen := range []bool{false, true} {
		name := "live-cache"
		if frozen {
			name = "snapshot"
		}
		b.Run(name, func(b *testing.B) {
			el := newElement(b)
			el.Editor.Do(vocab.Paste{Text: strings.Repeat("长文缩放测试。A paragraph with **strong**, *italic* and 中文文字.\n\n", 300)}, time.Unix(100, 0))
			el.Editor.Do(vocab.Move{Unit: vocab.ToPageEdge, Dir: vocab.Backward}, time.Unix(101, 0))
			el.Transition = frozen
			scale := float32(1)
			tt := ui.NewTester(func(c *ui.Context) {
				box := ui.Box(c).Size(3008, 1692).TransformOrigin(0, 0).Scale(scale, scale)
				if !frozen {
					box.CacheScaled()
				}
				box.Children(func() { el.View(c) })
			}, 3008, 1692)
			tt.SetScale(2)
			tt.Frame()
			tt.Image()
			b.ReportAllocs()
			b.ResetTimer()
			var recordTime time.Duration
			for n := 0; n < b.N; n++ {
				el.snapshot = nil // Include one fresh capture per round trip.
				for i := 0; i < 24; i++ {
					scale = 0.12 + 0.88*float32(i)/23
					started := time.Now()
					tt.Advance(16 * time.Millisecond)
					tt.Frame()
					recordTime += time.Since(started)
					tt.Image()
				}
				for i := 0; i < 24; i++ {
					scale = 1 - 0.88*float32(i)/23
					started := time.Now()
					tt.Advance(16 * time.Millisecond)
					tt.Frame()
					recordTime += time.Since(started)
					tt.Image()
				}
			}
			b.ReportMetric(float64(recordTime.Nanoseconds())/float64(b.N*48), "record-ns/frame")
		})
	}
}
