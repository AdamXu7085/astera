package shell

import (
	"fmt"
	"testing"
)

// A sheet open on the desk carries the desk's number for its column; one
// the field does not show has no row to mark.
func TestAnOpenSheetCarriesItsDesksNumber(t *testing.T) {
	state, _, tester := onField(t, 1260, 850)
	state.Open = []Page{{ID: "1", Column: "1", Title: "Untitled"}, {ID: "7", Column: "7", Title: "Open chapter"}}
	inFront(state, "7")
	settle(tester)
	state.ShowField()
	settle(tester)
	row, ok := tester.Find("Chapter")
	if !ok {
		t.Fatal("Chapter's row should show.")
	}
	if _, ok := tester.Find("Open on the desk, column 2"); !ok {
		t.Fatalf("Chapter should carry the badge for column 2 (%v).", row)
	}
	if _, ok := tester.Find("Open on the desk, column 1"); ok {
		t.Fatal("A sheet the field does not show has no row to mark.")
	}
}

func TestDraggingOpenSheetHidesDeskMarkersUntilRelease(t *testing.T) {
	for _, listed := range []bool{false, true} {
		for _, selection := range []bool{false, true} {
			t.Run(fmt.Sprintf("list=%v/selection=%v", listed, selection), func(t *testing.T) {
				state, _, tester := onField(t, 1260, 850)
				state.Open = []Page{{ID: "7", Column: "7", Title: "Chapter"}, {ID: "8", Column: "8", Title: "Draft"}}
				inFront(state, "7")
				settle(tester)
				state.ShowField()
				if listed {
					state.toggleList()
				}
				settle(tester)
				badges := []string{"Open on the desk, column 1", "Open on the desk, column 2"}
				for _, label := range badges {
					if _, ok := tester.Find(label); !ok {
						t.Fatalf("missing resting badge %q", label)
					}
				}
				if selection {
					state.field.picked = []string{"sheet:7", "sheet:8"}
					tester.Frame()
				}
				row, _ := tester.Find("Chapter")
				x, y := row.X+row.W/2, row.Y+row.H/2
				tester.Press(x, y)
				for i := 1; i <= 10; i++ {
					tester.Move(x+float32(i)*6, y-float32(i)*4)
					tester.Frame()
				}
				if state.field.drag == nil {
					t.Fatal("drag did not start")
				}
				if _, ok := tester.Find(badges[0]); ok {
					t.Fatal("dragged row still shows desk marker")
				}
				_, otherShown := tester.Find(badges[1])
				if otherShown == selection {
					t.Fatal("desk markers did not follow the carried selection")
				}
				tester.Release(x+60, y-40)
				settle(tester)
				for _, label := range badges {
					if _, ok := tester.Find(label); !ok {
						t.Fatalf("marker %q did not return after release", label)
					}
				}
				if len(state.Open) != 2 {
					t.Fatal("drag changed the open documents")
				}
			})
		}
	}
}
