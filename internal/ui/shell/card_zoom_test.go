package shell

import (
	"fmt"
	"testing"
	"time"
)

func TestHomeNoLongerExposesDeskOrTray(t *testing.T) {
	state, library, tester := onField(t, 1260, 850)
	for _, label := range []string{"Go to the desk", "Sheets in the tray", "Desk lane", "New Sheet on the Desk"} {
		if _, ok := tester.Find(label); ok {
			t.Fatalf("home still exposes %q", label)
		}
	}
	row, ok := tester.Find("Chapter")
	if !ok {
		t.Fatal("sheet should remain on field")
	}
	before := len(library.calls)
	dragTo(tester, row.X+row.W/2, row.Y+row.H/2, 1250, 740)
	if len(state.trayIDs()) != 0 || state.OnDesk() || len(library.calls) != before {
		t.Fatal("removed right shelf still accepts drops")
	}
	if _, ok := tester.Find("Chapter"); !ok {
		t.Fatal("removing tray must not hide a sheet")
	}
}

func TestSheetZoomStartsAtClickedRowInFieldAndList(t *testing.T) {
	for _, size := range []struct{ w, h int }{{1260, 850}, {3008, 1692}} {
		for _, listed := range []bool{false, true} {
			for _, label := range []string{"Chapter", "Draft"} {
				t.Run(fmt.Sprintf("%d/list=%v/%s", size.w, listed, label), func(t *testing.T) {
					state, _, tester := onField(t, size.w, size.h)
					if listed {
						state.toggleList()
						settle(tester)
					}
					row, ok := tester.Find(label)
					if !ok {
						t.Fatalf("%s missing", label)
					}
					if err := tester.Click(label); err != nil {
						t.Fatal(err)
					}
					origin := state.deskRest(float32(size.w), float32(size.h))
					want := stageRect{X: row.X, Y: row.Y, W: row.W, H: row.H}
					if abs(origin.X-want.X) > 1 || abs(origin.Y-want.Y) > 1 || abs(origin.W-want.W) > 1 || abs(origin.H-want.H) > 1 {
						t.Fatalf("zoom origin %+v does not match clicked row %+v", origin, want)
					}
					scene := buildStage(float32(size.w), float32(size.h), 0, origin, aside)
					x := float32(size.w)/2 + scene.Desk.Offset.X - scene.Desk.Viewport.W/2
					y := float32(size.h)/2 + scene.Desk.Offset.Y - scene.Desk.Viewport.H/2
					if abs(x-want.X) > 1 || abs(y-want.Y) > 1 || abs(scene.Desk.Viewport.H-want.H) > 1 {
						t.Fatal("flight does not begin at row bounds")
					}
					settle(tester)
					if !state.OnDesk() || state.view < 0.999 {
						t.Fatal("sheet did not expand to desk")
					}
					state.ShowField()
					settle(tester)
					if _, ok := tester.Find("Go to the desk"); ok {
						t.Fatal("desk corner returned after closing sheet")
					}
				})
			}
		}
	}
}

func TestCardZoomOriginScalesWithWindowResize(t *testing.T) {
	state := New()
	state.desk.origin = stageRect{X: .2, Y: .3, W: .25, H: .1}
	got := state.deskRest(3008, 1692)
	scene := buildStage(3008, 1692, 1, got, aside)
	if scene.Desk.Viewport != (stageSize{W: 3008, H: 1692}) || scene.Desk.Offset != (stagePoint{}) || scene.Desk.Scale != 1 {
		t.Fatal("flight must end at full window after resize")
	}
}

func TestReturningSheetReappearsDuringFinalHandoff(t *testing.T) {
	for _, listed := range []bool{false, true} {
		t.Run(fmt.Sprint("list=", listed), func(t *testing.T) {
			state, _, tester := onField(t, 1260, 850)
			if listed {
				state.toggleList()
				settle(tester)
			}
			before, ok := tester.Find("Chapter")
			if !ok {
				t.Fatal("missing source row")
			}
			if err := tester.Click("Chapter"); err != nil {
				t.Fatal(err)
			}
			settle(tester)
			state.returnToField()
			tester.Frame()
			sawHome, sawEarlyReveal := false, false
			for range 100 {
				tester.Advance(16 * time.Millisecond)
				tester.Frame()
				if state.view == 0 {
					break
				}
				if _, ok := tester.Access("Chapter"); ok {
					if state.view >= deskReturnRowReveal {
						t.Fatalf("source row visible too early at progress %v", state.view)
					}
					sawEarlyReveal = true
				} else if state.view < deskReturnRowReveal {
					t.Fatalf("source row missing during final handoff at %v", state.view)
				}
				if state.view < 0.9 {
					if _, ok := tester.Access("Draft"); ok {
						sawHome = true
					}
					if r, ok := state.field.rowWindows["sheet:7"]; !ok || abs(r.W-before.W) > 1 || abs(r.H-before.H) > 1 {
						t.Fatalf("transparent row lost its layout: %+v, want %+v", r, before)
					}
				}
			}
			if !sawEarlyReveal {
				t.Fatal("source row must reappear before spring settles")
			}
			if !sawHome {
				t.Fatal("other home rows should remain visible during return")
			}
			if state.view != 0 {
				t.Fatal("return did not finish")
			}
			if _, ok := tester.Access("Chapter"); !ok {
				t.Fatal("source row remained hidden after landing")
			}
			after, ok := tester.Find("Chapter")
			if !ok || abs(after.W-before.W) > 1 || abs(after.H-before.H) > 1 {
				t.Fatalf("source row did not return in place: %+v, want %+v", after, before)
			}
			// Reversing a return restores the ordinary opening behavior.
			if err := tester.Click("Chapter"); err != nil {
				t.Fatal(err)
			}
			settle(tester)
			state.returnToField()
			tester.Frame()
			tester.Advance(160 * time.Millisecond)
			tester.Frame()
			state.ShowDesk()
			tester.Frame()
			if _, ok := tester.Access("Chapter"); !ok {
				t.Fatal("return-only hiding leaked into reopening")
			}
		})
	}
}

func TestSourceRowRevealAvoidsBlankSpringTail(t *testing.T) {
	last := float32(0)
	for _, at := range []float32{1, .08, .04, .02, .015, .01, .005, .001, 0} {
		shown := deskSourceVisibility(at)
		if shown < last || shown < 0 || shown > 1 {
			t.Fatalf("nonmonotonic reveal at %v: %v", at, shown)
		}
		if at >= deskReturnRowReveal && shown != 0 {
			t.Fatal("source revealed before preview faded")
		}
		if at <= .001 && shown < .99 {
			t.Fatal("source still blank after moving desk disappears")
		}
		last = shown
	}
	if deskSourceVisibility(.01) != .5 || last != 1 {
		t.Fatal("source must fade in smoothly and finish opaque")
	}
}
