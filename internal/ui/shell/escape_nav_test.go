package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Escape returns to the place the field actually came from, not the
// parent in the group hierarchy: a subgroup clicked straight from home
// goes back home, while one entered through its parent steps back
// through the parent.
func TestEscapeReturnsToThePlaceCameFrom(t *testing.T) {
	state, library := nestedGroupState()
	library.desk = state
	state.ShowField()
	tester := ui.NewTester(state.View, 1260, 850)
	settle(tester)

	arc, _ := library.Group("3")
	state.into(arc, stageRect{})
	settle(tester)
	if got := state.FieldQuery(); got != "$in:Arc" {
		t.Fatalf("entered Arc directly, query is %q", got)
	}
	state.escapeField()
	settle(tester)
	if got := state.FieldQuery(); got != "" {
		t.Fatalf("Escape from a subgroup entered from home should go home, query is %q", got)
	}

	novel, _ := library.Group("2")
	state.into(novel, stageRect{})
	settle(tester)
	state.into(arc, stageRect{})
	settle(tester)
	state.escapeField()
	settle(tester)
	if got := state.FieldQuery(); got != "$in:Novel" {
		t.Fatalf("Escape from a subgroup entered through its parent should return there, query is %q", got)
	}
	state.escapeField()
	settle(tester)
	if got := state.FieldQuery(); got != "" {
		t.Fatalf("second Escape should go home, query is %q", got)
	}
}

// Settings opened from a group return to that group, stepping through
// the settings top on the way; a selection is let go before any of it.
func TestEscapeFromSettingsReturnsToItsOrigin(t *testing.T) {
	state, library := nestedGroupState()
	library.desk = state
	state.AppSettings = &fakeSettings{tall: 40}
	state.ShowField()
	tester := ui.NewTester(state.View, 1260, 850)
	settle(tester)

	arc, _ := library.Group("3")
	state.into(arc, stageRect{})
	settle(tester)
	state.field.picked = []string{"group:4"}
	state.escapeField()
	if len(state.field.picked) != 0 || state.FieldQuery() != "$in:Arc" {
		t.Fatalf("Escape should let the selection go first, picked %v query %q", state.field.picked, state.FieldQuery())
	}

	state.ShowSettings()
	settle(tester)
	state.intoSettings("Editor", "", stageRect{})
	settle(tester)
	state.escapeField()
	settle(tester)
	if got := state.FieldQuery(); got != "$settings" {
		t.Fatalf("Escape from a settings category should return to the settings top, query is %q", got)
	}
	state.escapeField()
	settle(tester)
	if got := state.FieldQuery(); got != "$in:Arc" {
		t.Fatalf("Escape from settings should return to the group they were opened from, query is %q", got)
	}
	state.escapeField()
	settle(tester)
	if got := state.FieldQuery(); got != "" {
		t.Fatalf("Escape from the group should then go home, query is %q", got)
	}
}
