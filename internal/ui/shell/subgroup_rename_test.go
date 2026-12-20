package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A subgroup stands as a row in its parent's card, not as a head, so
// naming it has to happen on that row: making one starts there, and
// the row's own menu can start it again.
func TestANewSubgroupIsNamedOnItsRow(t *testing.T) {
	state, library := nestedGroupState()
	library.desk = state
	state.ShowField()
	tester := ui.NewTester(state.View, 1260, 800)
	settle(tester)

	state.newGroup("2")
	settle(tester)
	if state.field.renaming != "new-group-1" {
		t.Fatalf("a new subgroup should be renaming, renaming %q", state.field.renaming)
	}
	if _, ok := tester.Find("Group name"); !ok {
		t.Fatal("the new subgroup's row should show its name input")
	}

	// The default name stands selected, so typing replaces it.
	tester.Type("Part")
	tester.Frame()
	if state.field.renameName != "Part" {
		t.Fatalf("typing should replace the selected default name, got %q", state.field.renameName)
	}
	tester.Key(0, ui.KeyEnter)
	settle(tester)
	if state.field.renaming != "" {
		t.Fatalf("Enter should end renaming, renaming %q", state.field.renaming)
	}
	if g, ok := library.Group("new-group-1"); !ok || g.Name != "Part" {
		t.Fatalf("the committed name should persist, got %+v", g)
	}
}

func TestASubgroupRenamesFromItsRowsMenu(t *testing.T) {
	state, library := nestedGroupState()
	library.desk = state
	state.ShowField()
	tester := ui.NewTester(state.View, 1260, 800)
	settle(tester)

	arc, ok := tester.Find("Arc")
	if !ok {
		t.Fatal("the subgroup's row should show in Novel's card")
	}
	tester.RightClickAt(arc.X+arc.W/2, arc.Y+arc.H/2)
	tester.Frame()
	if err := tester.ChooseMenuItem("Rename…"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if state.field.renaming != "3" {
		t.Fatalf("Rename should start on the subgroup, renaming %q", state.field.renaming)
	}
	if _, ok := tester.Find("Group name"); !ok {
		t.Fatal("the subgroup's row should show its name input")
	}

	tester.Type("Volume")
	tester.Frame()
	tester.Key(0, ui.KeyEnter)
	settle(tester)
	if g, ok := library.Group("3"); !ok || g.Name != "Volume" {
		t.Fatalf("the committed name should persist, got %+v", g)
	}
}
