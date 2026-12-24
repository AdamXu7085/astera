package shell

import (
	"testing"
	"time"
)

// The view switch stands in the top-right corner, its two choices side
// by side on the title line, above Home and the field's top row, tight
// to the corner with as much padding from the right edge as from the
// top; pressed, it turns the place between field and list as it did
// in the lane, and the list's first row keeps clear air under it.
func TestTheViewSwitchStandsInTheTopRightCorner(t *testing.T) {
	state, _, tester := onField(t, 1260, 850)
	home, _ := tester.Find("Home")
	field, okField := tester.Find("View as Field")
	list, okList := tester.Find("View as List")
	if !okField || !okList {
		t.Fatalf("the view switch should stand on the field: field %v, list %v", okField, okList)
	}
	if abs(field.Y-list.Y) > 0.5 || list.X <= field.X+field.W {
		t.Fatalf("the choices should stand side by side, field first: field %v, list %v", field, list)
	}
	// On the title line, above Home, and tight to the corner: the
	// capsule (its choices' own padding aside) stands as far from the
	// right edge as from the top, and no further than the title line's
	// own inset from either.
	if field.Y+field.H > home.Y {
		t.Fatalf("the switch should stand above Home, on the title line: switch %v, Home %v", field, home)
	}
	top, right := field.Y-3, 1260-(list.X+list.W)-3
	if abs(right-top) > 0.5 || right > chromeInset+0.5 {
		t.Fatalf("the switch should stand tight in the corner, right padding as top: top %v, right %v", top, right)
	}
	if err := tester.Click("View as List"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if !state.listed() {
		t.Fatal("pressed, the list choice should show the place as a list")
	}
	// The list's first row stands clear under the switch, never
	// touching it however full the place is.
	list, _ = tester.Find("View as List")
	if chapter, ok := tester.Find("Chapter"); ok && chapter.Y < list.Y+list.H+8 {
		t.Fatalf("the list's first row should keep clear of the switch: row %v, switch %v", chapter, list)
	}
	if err := tester.Click("View as Field"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if state.listed() {
		t.Fatal("pressed again, the field choice should show the place as a field")
	}
}

// The desk's close and the view switch share the top-right corner, so
// coming back from the desk the switch is shielded from the pointer a
// moment: the second press of a fast double press on the close falls on
// nothing, and only once the shield has passed does a press turn the
// view. The keyboard's verb is never shielded.
func TestTheViewSwitchIsShieldedAfterLeavingTheDesk(t *testing.T) {
	state, _, tester := onField(t, 1260, 850)
	state.CloseColumnID = func(string) { state.Open = nil }
	if err := tester.Click("Chapter"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if !state.OnDesk() {
		t.Fatal("the sheet should stand on the desk")
	}
	if err := closeSheet(tester, "Sheet 7"); err != nil {
		t.Fatal(err)
	}
	if state.OnDesk() {
		t.Fatal("closing the last sheet should come back to the field")
	}
	// At once, as the double press's second press comes: no turn, and
	// the press does not fall through to the desk still shrinking.
	tester.Advance(50 * time.Millisecond)
	tester.Frame()
	// Pressed by position, as the double press lands: the shield
	// takes the press, so it never reaches the switch beneath.
	if r, ok := tester.Find("View as List"); ok {
		tester.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	} else {
		t.Fatal("the view switch should stand under the shield")
	}
	if state.listed() || state.OnDesk() {
		t.Fatalf("shielded, the press should do nothing: listed %v, on desk %v", state.listed(), state.OnDesk())
	}
	// The verb, being the keyboard's, turns it even under the shield,
	// and back.
	state.DoVerb(VerbViewList)
	if !state.listed() {
		t.Fatal("the verb should turn the view under the shield")
	}
	state.DoVerb(VerbViewList)
	if state.listed() {
		t.Fatal("the verb should turn the view back under the shield")
	}
	// Once the shield has passed, a press turns it as it did.
	tester.Advance(viewSwitchShield + 50*time.Millisecond)
	tester.Frame()
	if err := tester.Click("View as List"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if !state.listed() {
		t.Fatal("the shield past, the press should show the place as a list")
	}
}

// The switch stands only where how the place is shown is a choice: the
// library field. The trash, the settings, the commands and the desk
// have no such choice, so it is away there.
func TestTheViewSwitchStandsOnlyOnTheLibraryField(t *testing.T) {
	state, _, _ := onField(t, 1260, 850)
	if !state.viewSwitchShown() {
		t.Fatal("on the library field the switch should stand")
	}
	for _, q := range []string{"$trash", "$settings", ">"} {
		state.SetFieldQuery(q)
		if state.viewSwitchShown() {
			t.Fatalf("at %q the switch should be away", q)
		}
	}
	state.SetFieldQuery("")
	if desk := openState(); desk.viewSwitchShown() {
		t.Fatal("on the desk the switch should be away")
	}
}

// In a list the contents rail stands at the right edge; its stand
// must not cover the view switch in the corner above it. Pressed by
// the pointer where they stand — not by name, which no covering
// strip can refuse — the choices turn the place back and forth,
// again and again.
func TestTheViewSwitchAnswersThePointerInTheList(t *testing.T) {
	state, library, tester := onField(t, 1260, 850)
	library.extraSheets = 40
	press := func(label string) {
		t.Helper()
		choice, ok := tester.Find(label)
		if !ok {
			t.Fatalf("%q should stand in the corner", label)
		}
		tester.Press(choice.X+choice.W/2, choice.Y+choice.H/2)
		tester.Release(choice.X+choice.W/2, choice.Y+choice.H/2)
		settle(tester)
	}
	for range 2 {
		press("View as List")
		if !state.listed() {
			t.Fatal("pressed, the list choice should show the place as a list")
		}
		if _, ok := tester.Find("Go to Novel"); !ok {
			t.Fatal("in the list, the contents rail should stand at the right edge")
		}
		press("View as Field")
		if state.listed() {
			t.Fatal("pressed in the list, the field choice should show the place as a field")
		}
	}
}

// The fill slides only on a turn made while the switch stands.
// Away in the trash it keeps its stand — listed reads the trash's
// view there, not home's — so coming home it already stands at the
// list, with no slide across on arrival.
func TestTheViewSwitchFillKeepsItsStandAway(t *testing.T) {
	state, _, tester := onField(t, 1260, 850)
	if err := tester.Click("View as List"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if abs(state.field.viewThumb-1) > 0.01 {
		t.Fatalf("turned to the list, the fill should stand at the list: %v", state.field.viewThumb)
	}
	if err := tester.Click("Show Trash"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if state.viewSwitchShown() {
		t.Fatal("in the trash the switch should be away")
	}
	if abs(state.field.viewThumb-1) > 0.01 {
		t.Fatalf("away in the trash, the fill should keep its stand at the list: %v", state.field.viewThumb)
	}
	if err := tester.Click("Home"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !state.listed() || abs(state.field.viewThumb-1) > 0.01 {
		t.Fatalf("home again, the fill should already stand at the list, not slide there: listed %v, fill %v", state.listed(), state.field.viewThumb)
	}
	settle(tester)
	// A turn made while it stands still slides, at the damped pace.
	if err := tester.Click("View as Field"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(50 * time.Millisecond)
	tester.Frame()
	if state.field.viewThumb < 0.01 || state.field.viewThumb > 0.99 {
		t.Fatalf("turned while standing, the fill should be on its way, not there: %v", state.field.viewThumb)
	}
	settle(tester)
	if state.listed() || abs(state.field.viewThumb) > 0.01 {
		t.Fatalf("settled, the fill should stand at the field: listed %v, fill %v", state.listed(), state.field.viewThumb)
	}
}
