package shell

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A sheet dropped on the lane's trash goes to the trash, to be undone.
func TestTheTrashTakesWhatIsDroppedOnIt(t *testing.T) {
	state, library, tester := onField(t, 1260, 850)
	settle(tester)
	row, _ := tester.Find("Chapter")
	trash, ok := tester.Find("Show Trash")
	if !ok {
		t.Fatal("The lane's trash should stand.")
	}
	dragTo(tester, row.X+row.W/2, row.Y+row.H/2, trash.X+trash.W/2, trash.Y+trash.H/2)
	if !slices.Contains(library.calls, "trash 7") || state.field.notice == nil {
		t.Fatalf("Dropped on the trash, the sheet should go there, told: %v.", library.calls)
	}
}

// While something is dragged, the field's place changes to a group held
// over long enough, and the drag goes on there.
func TestAGroupHeldOverIsGoneInto(t *testing.T) {
	state, _, tester := onField(t, 1260, 850)
	settle(tester)
	row, _ := tester.Find("Draft")
	head, _ := tester.Find("Novel")
	tester.Press(row.X+row.W/2, row.Y+row.H/2)
	x, y := head.X+head.W/2, head.Y+head.H/2
	for i := 1; i <= 10; i++ {
		f := float32(i) / 10
		tester.Move(row.X+row.W/2+(x-row.X-row.W/2)*f, row.Y+row.H/2+(y-row.Y-row.H/2)*f)
		tester.Frame()
	}
	if state.field.drag == nil {
		t.Fatal("The drag should be known to the field.")
	}
	tester.Advance(300 * time.Millisecond)
	tester.Frame()
	if state.FieldQuery() != "" {
		t.Fatalf("Not yet held long enough, the field should stay: %q.", state.FieldQuery())
	}
	for range 13 {
		tester.Advance(100 * time.Millisecond)
		tester.Frame()
	}
	if state.FieldQuery() != "$in:Novel" {
		t.Fatalf("Held over Novel, the field should go into it: %q.", state.FieldQuery())
	}
	tester.Release(x, y)
	settle(tester)
}

// A sheet dragged while selected with others carries them all, counted on
// it, and the trash takes every one.
func TestADraggedSelectionGoesTogether(t *testing.T) {
	state, library, tester := onField(t, 1260, 850)
	settle(tester)
	state.field.picked = []string{"sheet:7", "sheet:8"}
	row, _ := tester.Find("Chapter")
	trash, _ := tester.Find("Show Trash")
	tester.Press(row.X+row.W/2, row.Y+row.H/2)
	for i := 1; i <= 10; i++ {
		f := float32(i) / 10
		tester.Move(row.X+row.W/2+(trash.X-row.X-row.W/2)*f, row.Y+row.H/2+(trash.Y-row.Y-row.H/2)*f)
		tester.Frame()
	}
	if _, ok := tester.Find("2 sheets"); !ok {
		t.Error("Dragged with another, the sheet should be counted as two.")
	}
	tester.Release(trash.X+trash.W/2, trash.Y+trash.H/2)
	settle(tester)
	if !slices.Contains(library.calls, "trash 7") || !slices.Contains(library.calls, "trash 8") {
		t.Fatalf("Both sheets should go to the trash: %v.", library.calls)
	}
}

// A drag finds the lane's trash and the tray from about them, not on them
// alone: let go just past their edges, they take what is dropped.
func TestSmallTargetsAreFoundFromAround(t *testing.T) {
	state, library, tester := onField(t, 1260, 850)
	settle(tester)
	row, _ := tester.Find("Chapter")
	trash, _ := tester.Find("Show Trash")
	dragTo(tester, row.X+row.W/2, row.Y+row.H/2, trash.X+trash.W+dropReach/2, trash.Y+trash.H/2)
	if !slices.Contains(library.calls, "trash 7") {
		t.Fatalf("Let go just past the trash, the sheet should go in it: %v.", library.calls)
	}

	// Holding a sheet, the tray stands as its capsule at the
	// bottom-right; an empty tray stands nowhere to aim short of.
	state, _, tester = trayState(t, "extra-0")
	tray, _ := tester.Find("Sheets in the tray")
	row, _ = tester.Find("Chapter")
	dragTo(tester, row.X+row.W/2, row.Y+row.H/2, tray.X-dropReach/2, tray.Y+tray.H/2)
	if !slices.Equal(state.trayIDs(), []string{"extra-0", "7"}) {
		t.Fatalf("Let go just short of the tray, the sheet should be set aside: %v.", state.trayIDs())
	}
}

// threeGroups is the field with three groups beside the Inbox, for what
// is done to several groups at once.
func threeGroups(t *testing.T) (*State, *fakeLibrary, *ui.Tester) {
	t.Helper()
	state, library := libraryState()
	library.groupTree = map[string][]GroupItem{
		"": {
			{ID: "1", Name: "Inbox", Count: 1, Inbox: true},
			{ID: "2", Name: "Novel", Count: 1},
			{ID: "3", Name: "Arc"},
			{ID: "6", Name: "Coda"},
		},
	}
	state.ShowField()
	tester := ui.NewTester(state.View, 1260, 850)
	settle(tester)
	return state, library, tester
}

// A group dragged while selected with others carries them all, counted
// on it, and the trash takes every one, as the selection's menu does.
func TestADraggedGroupSelectionGoesTogether(t *testing.T) {
	state, library, tester := threeGroups(t)
	state.field.picked = []string{"group:2", "group:3", "group:6"}
	head, _ := tester.Find("Novel")
	trash, _ := tester.Find("Show Trash")
	tester.Press(head.X+head.W/2, head.Y+head.H/2)
	for i := 1; i <= 10; i++ {
		f := float32(i) / 10
		tester.Move(head.X+head.W/2+(trash.X-head.X-head.W/2)*f, head.Y+head.H/2+(trash.Y-head.Y-head.H/2)*f)
		tester.Frame()
	}
	counted := false
	for _, label := range []string{"3 groups", "3 Groups"} {
		if _, ok := tester.Find(label); ok {
			counted = true
		}
	}
	if !counted {
		t.Error("Dragged with two others, the group should be counted as three.")
	}
	tester.Release(trash.X+trash.W/2, trash.Y+trash.H/2)
	settle(tester)
	for _, want := range []string{"trash group 2", "trash group 3", "trash group 6"} {
		if !slices.Contains(library.calls, want) {
			t.Fatalf("Every selected group should go to the trash, %q missing: %v.", want, library.calls)
		}
	}
	if len(state.field.picked) != 0 || state.field.notice == nil {
		t.Fatalf("The selection should be let go, told as one change: picked %v.", state.field.picked)
	}
}

// A group dragged from outside the selection goes to the trash alone,
// and the selection stands.
func TestAnUnselectedGroupDraggedToTrashGoesAlone(t *testing.T) {
	state, library, tester := threeGroups(t)
	state.field.picked = []string{"group:3", "group:6"}
	dragOnto(t, tester, "Novel", "Show Trash")
	if !slices.Contains(library.calls, "trash group 2") {
		t.Fatalf("The dragged group should go to the trash: %v.", library.calls)
	}
	for _, unwanted := range []string{"trash group 3", "trash group 6"} {
		if slices.Contains(library.calls, unwanted) {
			t.Fatalf("An unselected drag should not take the selection, %q went: %v.", unwanted, library.calls)
		}
	}
	if !slices.Equal(state.field.picked, []string{"group:3", "group:6"}) {
		t.Fatalf("The selection should stand: %v.", state.field.picked)
	}
}

// A selection of groups and sheets alike goes whole when one of it is
// dragged to the trash; nothing selected is left behind silently.
func TestAMixedSelectionDraggedToTrashGoesWhole(t *testing.T) {
	state, library, tester := threeGroups(t)
	state.field.picked = []string{"group:2", "sheet:7"}
	dragOnto(t, tester, "Novel", "Show Trash")
	if !slices.Contains(library.calls, "trash group 2") || !slices.Contains(library.calls, "trash 7") {
		t.Fatalf("Group and sheet alike should go to the trash: %v.", library.calls)
	}
	if len(state.field.picked) != 0 {
		t.Fatalf("The selection should be let go: %v.", state.field.picked)
	}
}
