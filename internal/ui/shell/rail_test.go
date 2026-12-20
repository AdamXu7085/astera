package shell

import (
	"strings"
	"testing"
)

// A long list's rail holds a stop for each divider; pressed, a stop
// brings its divider to the list's top.
func TestTheRailTakesTheListToADivider(t *testing.T) {
	state, library, tester := onField(t, 1260, 850)
	library.extraSheets = 40
	state.toggleList()
	settle(tester)
	var stops []string
	for _, n := range tester.AccessAll() {
		if name, ok := strings.CutPrefix(n.Name, "Go to "); ok {
			stops = append(stops, name)
		}
	}
	if len(stops) < 2 {
		t.Fatalf("A long list should have a stop for each divider, not %v.", stops)
	}
	if err := tester.Click("Go to " + stops[0]); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if state.field.scroll != max(state.field.lo, 0) {
		t.Fatalf("Pressed, the first stop should bring the list to its top, not %v (lo %v).", state.field.scroll, state.field.lo)
	}
}

// The list's rail stands at the window's right edge, centred down it —
// the mirror of where it stood at the left — clear of the view switch
// in the top-right corner.
func TestTheRailStandsAtTheRightEdgeCentred(t *testing.T) {
	state, library, tester := onField(t, 1260, 850)
	library.extraSheets = 40
	state.toggleList()
	settle(tester)
	var stops []string
	for _, n := range tester.AccessAll() {
		if name, ok := strings.CutPrefix(n.Name, "Go to "); ok {
			stops = append(stops, name)
		}
	}
	if len(stops) < 2 {
		t.Fatalf("A long list should have a stop for each divider, not %v.", stops)
	}
	first, _ := tester.Find("Go to " + stops[0])
	last, _ := tester.Find("Go to " + stops[len(stops)-1])
	if first.X < 1260/2 || abs(first.X+first.W-1260) > 0.5 {
		t.Fatalf("the rail should stand at the right edge: %v", first)
	}
	if centre := (first.Y + last.Y + last.H) / 2; abs(centre-850/2) > 1 {
		t.Fatalf("the rail should stand centred down the window: centre %v, first %v, last %v", centre, first, last)
	}
	if list, ok := tester.Find("View as List"); ok && first.Y < list.Y+list.H {
		t.Fatalf("the rail should keep clear of the view switch: rail %v, switch %v", first, list)
	}
}

// An open sheet with at least two headings shows an outline rail on its
// right edge, mirroring the list rail; clicking a tick invokes
// GoToOutline with that heading's node ID.
func TestThePageOutlineRailJumpsToClickedHeading(t *testing.T) {
	state, _, tester := onDesk(t)
	var jumped []uint64
	state.GoToOutline = func(node uint64) { jumped = append(jumped, node) }
	state.Outline = []OutlineItem{
		{Node: 101, Level: 1, Title: "Introduction"},
		{Node: 102, Level: 2, Title: "Architecture"},
		{Node: 103, Level: 2, Title: "Conclusion"},
	}
	state.OutlineCurrent = 0
	settle(tester)
	first, _ := tester.Find("Go to Introduction")
	last, _ := tester.Find("Go to Conclusion")
	if first.X < 1260/2 || abs(first.X+first.W-1260) > 0.5 {
		t.Fatalf("the outline rail should stand at the right edge: %v", first)
	}
	if centre := (first.Y + last.Y + last.H) / 2; centre < 850/3 || centre > 2*850/3 {
		t.Fatalf("the outline rail should stand about the window's middle: centre %v, first %v, last %v", centre, first, last)
	}
	// Hovering the rail brings its preview card up to the ticks' left,
	// naming the heading under the pointer: the card is anchored from
	// the right edge, not counted from the strip's width, which put it
	// off the sheet column's left and clipped it away.
	if _, ok := tester.Find("Architecture"); ok {
		t.Fatalf("the preview card should stand only while the rail is hovered")
	}
	mid := (first.Y + last.Y + last.H) / 2
	tester.Move(1250, mid)
	settle(tester)
	card, ok := tester.Find("Architecture")
	if !ok {
		t.Fatalf("hovering the outline rail should show its preview card")
	}
	if card.X <= 0 || card.X+card.W > 1260-40 {
		t.Fatalf("the preview card should stand left of the ticks, clear of the longest: %v", card)
	}
	if abs(card.Y+card.H/2-mid) > 40 {
		t.Fatalf("the preview card should stand by the hovered tick: card %v, tick centre %v", card, mid)
	}
	if err := tester.Click("Go to Architecture"); err != nil {
		t.Fatal(err)
	}
	if len(jumped) != 1 || jumped[0] != 102 {
		t.Fatalf("GoToOutline called with %v, want [102]", jumped)
	}
	// A sheet with fewer than two headings hides the rail.
	state.Outline = []OutlineItem{{Node: 101, Level: 1, Title: "Only"}}
	settle(tester)
	for _, n := range tester.AccessAll() {
		if strings.HasPrefix(n.Name, "Go to ") {
			t.Fatalf("single-heading sheet should hide outline rail, found %q", n.Name)
		}
	}
}
