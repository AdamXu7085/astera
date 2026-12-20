package shell

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// dragOnto drags what shows from onto what shows to, the pointer moving
// there in steps, a frame each, as a hand does.
func dragOnto(t *testing.T, tester *ui.Tester, from, to string) {
	t.Helper()
	a, ok := tester.Find(from)
	if !ok {
		t.Fatalf("%q is not shown", from)
	}
	b, ok := tester.Find(to)
	if !ok {
		t.Fatalf("%q is not shown", to)
	}
	x, y := a.X+a.W/2, a.Y+a.H/2
	tx, ty := b.X+b.W/2, b.Y+b.H/2
	tester.Press(x, y)
	for i := 1; i <= 10; i++ {
		f := float32(i) / 10
		tester.Move(x+(tx-x)*f, y+(ty-y)*f)
		tester.Frame()
	}
	tester.Release(tx, ty)
	tester.Frame()
	settle(tester)
}

// A group's card takes a sheet and a group dropped on it, each filed in
// the group.
func TestAGroupCardTakesSheetsAndGroups(t *testing.T) {
	for _, tc := range []struct {
		name, from, to, want string
	}{
		{"a sheet onto a group", "Chapter", "Arc", "move 7 to 3"},
		{"a group onto a group", "Coda", "Arc", "move group 6 to 3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state, library := libraryState()
			library.groupTree = map[string][]GroupItem{
				"":  {{ID: "1", Name: "Inbox", Inbox: true}, {ID: "2", Name: "Novel", HasGroups: true}},
				"2": {{ID: "3", Name: "Arc"}, {ID: "6", Name: "Coda"}},
			}
			state.ShowField()
			state.SetFieldQuery("$in:Novel")
			tester := ui.NewTester(state.View, 1260, 850)
			settle(tester)
			dragOnto(t, tester, tc.from, tc.to)
			if state.FieldQuery() != "$in:Novel" {
				t.Fatalf("drop entered destination: %q", state.FieldQuery())
			}
			if !slices.Contains(library.calls, tc.want) {
				t.Fatalf("The calls %v lack %q.", library.calls, tc.want)
			}
		})
	}
}

// Releasing before the deadline must never navigate, even after queued timers run.
func TestGroupDropDoesNotNavigateAfterRelease(t *testing.T) {
	for _, held := range []time.Duration{0, springFor - time.Millisecond} {
		t.Run(held.String(), func(t *testing.T) {
			state, library, tester := onField(t, 1260, 850)
			row, _ := tester.Find("Draft")
			head, _ := tester.Find("Novel")
			x, y := head.X+head.W/2, head.Y+head.H/2
			tester.Press(row.X+row.W/2, row.Y+row.H/2)
			tester.Move(x, y)
			tester.Frame()
			tester.Advance(held)
			if state.FieldQuery() != "" {
				t.Fatalf("entered before release: %q", state.FieldQuery())
			}
			tester.Release(x, y)
			if state.field.spring.id != "" {
				t.Fatal("release event did not cancel spring immediately")
			}
			tester.Frame()
			settle(tester)
			tester.Advance(2 * springFor)
			if !slices.Contains(library.calls, "move 8 to 2") {
				t.Fatalf("drop was not filed: %v", library.calls)
			}
			if state.FieldQuery() != "" {
				t.Fatalf("release navigated: %q", state.FieldQuery())
			}
			if state.field.spring.id != "" {
				t.Fatal("release left spring armed")
			}
		})
	}
}

func TestSpringWaitsExactly1250Milliseconds(t *testing.T) {
	state, _, tester := onField(t, 1260, 850)
	row, _ := tester.Find("Draft")
	head, _ := tester.Find("Novel")
	tester.Press(row.X+row.W/2, row.Y+row.H/2)
	tester.Move(head.X+head.W/2, head.Y+head.H/2)
	tester.Frame()
	tester.Advance(1249 * time.Millisecond)
	if state.FieldQuery() != "" {
		t.Fatalf("entered before 1250ms: %q", state.FieldQuery())
	}
	tester.Advance(time.Millisecond)
	tester.Frame()
	if state.FieldQuery() != "$in:Novel" {
		t.Fatalf("did not enter at 1250ms: %q", state.FieldQuery())
	}
}

func TestSpringStopsWhenDragIsCanceledOrLeaves(t *testing.T) {
	for _, cancel := range []bool{false, true} {
		t.Run(fmt.Sprint(cancel), func(t *testing.T) {
			state, _, tester := onField(t, 1260, 850)
			row, _ := tester.Find("Draft")
			head, _ := tester.Find("Novel")
			tester.Press(row.X+row.W/2, row.Y+row.H/2)
			tester.Move(head.X+head.W/2, head.Y+head.H/2)
			tester.Frame()
			tester.Advance(springFor - time.Millisecond)
			if cancel {
				tester.CancelPress()
			} else {
				tester.Move(1250, 840)
			}
			tester.Frame()
			tester.Advance(2 * springFor)
			if state.FieldQuery() != "" || state.field.spring.id != "" {
				t.Fatal("canceled/left drag navigated or kept its spring")
			}
		})
	}
}

// Even if a click is reported after a drop, it belongs to the old gesture
// until a new primary press. This also verifies that real later clicks work.
func TestGroupClickQuarantine(t *testing.T) {
	state := New()
	count := 0
	tester := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().ObserveInput(state.dragInput).Children(func() {
			btn := ui.ButtonBase(c.Key("group")).Size(200, 100).Label("Group")
			btn.Focus()
			if state.groupClicked(btn) {
				count++
			}
		})
	}, 300, 200)
	tester.Frame()
	state.field.dropClickBlocked = true
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if count != 0 {
		t.Fatal("residual activation escaped quarantine")
	}
	tester.Press(50, 50)
	tester.Release(50, 50)
	tester.Frame()
	if count != 1 {
		t.Fatalf("fresh click should navigate once: %d", count)
	}
}

// Simulate a stale hover and expired timer after release. Neither cached
// shell drag nor an old over=true may navigate without a primary press.
func TestSpringRejectsStaleHoverAfterRelease(t *testing.T) {
	state, _, tester := onField(t, 1260, 850)
	group := GroupItem{ID: "2", Name: "Novel"}
	tester = ui.NewTester(func(c *ui.Context) {
		state.field.drag = sheetDrag{id: "8"}
		state.field.spring = springing{id: "group:2", at: c.Now().Add(-2 * springFor)}
		state.springLoad(c, "group:2", group, true, stageRect{})
	}, 1260, 850)
	tester.Frame()
	if state.FieldQuery() != "" || state.field.spring.id != "" {
		t.Fatal("stale hover navigated without a pointer press")
	}
}
