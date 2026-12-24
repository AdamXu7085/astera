package shell

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// dockTrayState is the field at home with the shipped view, Novel
// holding Arc beside the Inbox.
func dockTrayState(t *testing.T) (*State, *fakeLibrary, *ui.Tester) {
	t.Helper()
	state, library := libraryState()
	library.groupTree = map[string][]GroupItem{
		"":  {{ID: "1", Name: "Inbox", Inbox: true}, {ID: "2", Name: "Novel", HasGroups: true}},
		"2": {{ID: "3", Name: "Arc"}},
	}
	library.extraSheets = 2
	state.ShowField()
	tester := ui.NewTester(state.View, 1260, 850)
	settle(tester)
	return state, library, tester
}

// Dragging a sheet raises the tray as a shelf at the bottom-right;
// dropped in, the sheet is set aside and the tray shrinks to its
// capsule, which stays across places, opens under the pointer, and
// dragging the sheet out onto a group files it there and empties
// the tray away.
func TestTheTrayRisesShrinksAndDelivers(t *testing.T) {
	state, library, tester := dockTrayState(t)
	if _, ok := tester.Find("Sheets in the tray"); ok {
		t.Fatal("Empty and carrying nothing, the tray should not stand.")
	}
	row, _ := tester.Find("Chapter")
	tester.Press(row.X+row.W/2, row.Y+row.H/2)
	for i := 1; i <= 10; i++ {
		f := float32(i) / 10
		tester.Move(row.X+row.W/2+(1100-row.X-row.W/2)*f, row.Y+row.H/2+(780-row.Y-row.H/2)*f)
		tester.Frame()
		if zero, ok := tester.Find("0"); ok && zero.X > 900 && zero.Y > 600 {
			t.Fatalf("Summoned empty, the tray should never flash a zero count badge, but one stands at %v.", zero)
		}
	}
	settle(tester)
	tray, ok := tester.Find("Sheets in the tray")
	if !ok || tray.W < 200 || tray.X+tray.W > 1260 || tray.Y+tray.H > 850 {
		t.Fatalf("Carrying a sheet, the tray shelf should stand at the bottom-right, but it is at %v.", tray)
	}
	if _, ok := tester.Find("Set sheets aside here"); !ok {
		t.Fatal("The empty tray's hint should be only 'Set sheets aside here'.")
	}
	if _, ok := tester.Find("Set sheets aside here. Emptied, each goes back where it was."); ok {
		t.Fatal("The empty tray's hint should not carry the longer sentence.")
	}
	tester.Release(tray.X+tray.W/2, tray.Y+tray.H/2)
	settle(tester)
	if !slices.Equal(state.trayIDs(), []string{"7"}) {
		t.Fatalf("Dropped in, the sheet should be set aside: %v.", state.trayIDs())
	}
	tester.Move(300, 300)
	settle(tester)
	capsule, ok := tester.Find("Sheets in the tray")
	if !ok || capsule.W > 120 || capsule.H > 60 {
		t.Fatalf("Holding a sheet, the tray should shrink to its capsule, but it is at %v.", capsule)
	}
	// Across places: into Novel and back home, the capsule stays.
	state.SetFieldQuery("$in:Novel")
	settle(tester)
	if _, ok := tester.Find("Sheets in the tray"); !ok {
		t.Fatal("The tray capsule should stay in a group.")
	}
	state.SetFieldQuery("")
	settle(tester)
	capsule, ok = tester.Find("Sheets in the tray")
	if !ok {
		t.Fatal("The tray capsule should stay back home.")
	}
	tester.Move(capsule.X+capsule.W/2, capsule.Y+capsule.H/2)
	settle(tester)
	if shelf, _ := tester.Find("Sheets in the tray"); shelf.W < 200 {
		t.Fatalf("The pointer on it, the tray should open into its shelf, but it is at %v.", shelf)
	}
	held, ok := tester.Find("Chapter")
	if !ok {
		t.Fatal("The shelf should show the sheet it holds.")
	}
	inbox, _ := tester.Find("Inbox")
	dragTo(tester, held.X+held.W/2, held.Y+held.H/2, inbox.X+inbox.W/2, inbox.Y+inbox.H/2)
	if !slices.Contains(library.calls, "move 7 to 1") || len(state.trayIDs()) != 0 {
		t.Fatalf("Dragged out onto a group, the sheet should be filed there and leave the tray: %v, %v.", library.calls, state.trayIDs())
	}
	tester.Move(300, 300)
	settle(tester)
	if _, ok := tester.Find("Sheets in the tray"); ok {
		t.Fatal("Emptied, the tray should be gone.")
	}
}

// A drag let go where the tray is not leaves no tray behind, and a
// selection dragged in is set aside whole.
func TestTheTrayTakesASelectionAndLeavesNothing(t *testing.T) {
	state, _, tester := dockTrayState(t)
	row, _ := tester.Find("Chapter")
	dragTo(tester, row.X+row.W/2, row.Y+row.H/2, 300, 760)
	if len(state.trayIDs()) != 0 {
		t.Fatalf("Let go on the ground, nothing should be set aside: %v.", state.trayIDs())
	}
	if _, ok := tester.Find("Sheets in the tray"); ok {
		t.Fatal("The drag over and the tray empty, it should sink away.")
	}
	state.field.picked = []string{"sheet:7", "sheet:8"}
	row, _ = tester.Find("Chapter")
	tester.Press(row.X+row.W/2, row.Y+row.H/2)
	for i := 1; i <= 10; i++ {
		f := float32(i) / 10
		tester.Move(row.X+row.W/2+(1100-row.X-row.W/2)*f, row.Y+row.H/2+(780-row.Y-row.H/2)*f)
		tester.Frame()
	}
	settle(tester)
	tray, _ := tester.Find("Sheets in the tray")
	tester.Release(tray.X+tray.W/2, tray.Y+tray.H/2)
	settle(tester)
	if !slices.Equal(state.trayIDs(), []string{"7", "8"}) {
		t.Fatalf("A selection dropped in should be set aside whole: %v.", state.trayIDs())
	}
}

// The tray's geometry morphs on the one open value: capsule to shelf
// anchored at the bottom-right, radius from half the capsule's height
// to the panel radius.
func TestTrayGeometryMorphsAnchored(t *testing.T) {
	capsule := trayGeometry(1260, 850, 1, 0, 2)
	shelf := trayGeometry(1260, 850, 1, 1, 2)
	mid := trayGeometry(1260, 850, 1, 0.5, 2)
	for _, g := range []trayGeom{capsule, mid, shelf} {
		if abs(g.x+g.w-1240) > 0.01 || abs(g.y+g.h-830) > 0.01 {
			t.Fatalf("The tray should stay anchored at the bottom-right: %v.", g)
		}
	}
	if capsule.radius != capsule.h/2 || mid.radius <= min(capsule.radius, shelf.radius) || mid.radius >= max(capsule.radius, shelf.radius) || mid.w <= capsule.w || mid.w >= shelf.w {
		t.Fatalf("Capsule, middle and shelf should morph in order: %v, %v, %v.", capsule, mid, shelf)
	}
}

// Summoned empty, no capsule layer stands to ghost its icon in the
// middle; holding sheets, it lets go by the opening's halfway. The
// header fades on the hint's own progress.
func TestTheTrayHeaderAndCapsuleFade(t *testing.T) {
	for _, open := range []float32{0, 0.25, 0.5, 1} {
		if got := trayCapsuleOpacity(0, open); got != 0 {
			t.Fatalf("Empty, the capsule should never show, but at open %v it is %v.", open, got)
		}
	}
	if trayCapsuleOpacity(2, 0) != 1 || trayCapsuleOpacity(2, 0.5) != 0 || trayCapsuleOpacity(2, 1) != 0 {
		t.Fatal("Holding sheets, the capsule should stand at rest and be gone by halfway open.")
	}
	if trayFade(0) != 0 || trayFade(0.5) != 0.5 || trayFade(1) != 1 {
		t.Fatal("The header should fade in with the opening, finishing with the hint.")
	}
}

// Sheets in the tray are Cmd-selected together: the tray stays open
// while the selection stands, and dragging one files them all.
func TestTheTraySelectionDragsTogether(t *testing.T) {
	state, library, tester := dockTrayState(t)
	state.toTray([]string{"7", "8"})
	settle(tester)
	capsule, ok := tester.Find("Sheets in the tray")
	if !ok {
		t.Fatal("Holding sheets, the tray capsule should stand.")
	}
	tester.Move(capsule.X+capsule.W/2, capsule.Y+capsule.H/2)
	settle(tester)
	if !state.trayPickRow("7", ui.Cmd) || !state.trayPickRow("8", ui.Cmd) {
		t.Fatal("Cmd-clicks in the tray should select, not open.")
	}
	tester.Move(300, 300)
	settle(tester)
	if shelf, _ := tester.Find("Sheets in the tray"); shelf.W < 200 {
		t.Fatalf("While its selection stands, the tray should stay open, but it is at %v.", shelf)
	}
	held, ok := tester.Find("Chapter")
	if !ok {
		t.Fatal("The open tray should show the selected sheets.")
	}
	inbox, _ := tester.Find("Inbox")
	dragTo(tester, held.X+held.W/2, held.Y+held.H/2, inbox.X+inbox.W/2, inbox.Y+inbox.H/2)
	if !slices.Contains(library.calls, "move 7 to 1") || !slices.Contains(library.calls, "move 8 to 1") {
		t.Fatalf("Dragged out together, both sheets should be filed: %v.", library.calls)
	}
	if len(state.trayIDs()) != 0 || len(state.lane.trayPicked) != 0 {
		t.Fatalf("Filed together, the tray and its selection should be empty: %v, %v.", state.trayIDs(), state.lane.trayPicked)
	}
	tester.Move(300, 300)
	settle(tester)
	if _, ok := tester.Find("Sheets in the tray"); ok {
		t.Fatal("Emptied of its selection, the tray should be gone.")
	}
}
