package shell

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// cardHeight is how tall the card id stands at rest in the field.
func cardHeight(state *State, id string) float32 {
	for _, fr := range state.field.rest {
		if fr.ID == id {
			return fr.Rect.H
		}
	}
	return 0
}

func TestTheNewSheetAreaFoldsUntilItsCardIsHovered(t *testing.T) {
	state, library, tester := onField(t, 1260, 800)

	// At rest the Inbox's area stands and Novel's is folded away, the
	// card the shorter for it.
	if !shapeHasCreate(state.field.shownShape["group:1"]) {
		t.Fatal("the Inbox's new-sheet area should always stand")
	}
	if shapeHasCreate(state.field.shownShape["group:2"]) {
		t.Fatal("Novel's new-sheet area should be folded at rest")
	}
	rest := cardHeight(state, "group:2")
	if rest == 0 {
		t.Fatal("Novel's card should stand in the field")
	}

	// The pointer in the card expands it downward, the card taller.
	head, ok := tester.Find("Novel")
	if !ok {
		t.Fatal("Novel's head should show")
	}
	tester.Move(head.X+head.W/2, head.Y+head.H/2)
	settle(tester)
	if !shapeHasCreate(state.field.shownShape["group:2"]) {
		t.Fatal("hovering Novel's card should expand its new-sheet area")
	}
	if grown := cardHeight(state, "group:2"); grown <= rest {
		t.Fatalf("the card should stand taller expanded: rest %v, grown %v", rest, grown)
	}

	// Pressing the expanded area makes the sheet in Novel.
	chapter, ok := tester.Find("Chapter")
	if !ok {
		t.Fatal("Chapter should show in Novel's card")
	}
	tester.ClickAt(chapter.X+chapter.W/2, chapter.Y+chapter.H+18)
	settle(tester)
	made := false
	for _, call := range library.calls {
		if strings.HasPrefix(call, "new sheet 2 ") {
			made = true
		}
	}
	if !made {
		t.Fatalf("pressing the area should make a sheet in Novel, calls %v", library.calls)
	}
}

func TestTheNewSheetAreaFoldsAgainWhenThePointerLeaves(t *testing.T) {
	state, _, tester := onField(t, 1260, 800)
	rest := cardHeight(state, "group:2")
	head, _ := tester.Find("Novel")
	tester.Move(head.X+head.W/2, head.Y+head.H/2)
	settle(tester)
	if cardHeight(state, "group:2") <= rest {
		t.Fatal("hovering should expand the card first")
	}
	tester.Move(10, 790)
	settle(tester)
	if shapeHasCreate(state.field.shownShape["group:2"]) {
		t.Fatal("leaving the card should fold its new-sheet area away")
	}
	if back := cardHeight(state, "group:2"); back != rest {
		t.Fatalf("the card should stand at its rest height again: rest %v, back %v", rest, back)
	}
	if !shapeHasCreate(state.field.shownShape["group:1"]) {
		t.Fatal("the Inbox's area should stand through it all")
	}
}

func TestAnEmptyGroupsCardIsQuietUntilHovered(t *testing.T) {
	state, library := libraryState()
	library.groupTree = map[string][]GroupItem{
		"": {
			{ID: "1", Name: "Inbox", Count: 1, Inbox: true},
			{ID: "3", Name: "Empty"},
			{ID: "2", Name: "Novel", Count: 1},
		},
	}
	library.groupParent = map[string]string{}
	library.desk = state
	state.ShowField()
	tester := ui.NewTester(state.View, 1260, 800)
	settle(tester)

	if shapeHasCreate(state.field.shownShape["group:3"]) {
		t.Fatal("an empty group's area should be folded at rest")
	}
	rest := cardHeight(state, "group:3")
	head, ok := tester.Find("Empty")
	if !ok {
		t.Fatal("the empty group's head should show")
	}
	tester.Move(head.X+head.W/2, head.Y+head.H/2)
	settle(tester)
	if !shapeHasCreate(state.field.shownShape["group:3"]) {
		t.Fatal("hovering an empty group should expand its new-sheet area")
	}
	if grown := cardHeight(state, "group:3"); grown <= rest {
		t.Fatalf("the empty card should stand taller expanded: rest %v, grown %v", rest, grown)
	}
}

// The area's opacity follows the card's growth: nothing at the
// folded height, so no dashed top is left standing in the card's
// bottom padding at rest, whole at the expanded height, and the
// same between them whichever way the card is travelling. The
// Inbox's area always stands whole.
func TestTheCreateAreaFadesWithTheCardsGrowth(t *testing.T) {
	m := blockMetrics{pad: 6, headGap: 6, rowGap: 4, control: 36}
	group := block{group: &GroupItem{ID: "2", Name: "Novel"}}
	// Folded the card stands 200 tall, expanded a row gap and the
	// area taller at 240.
	folded := shape{size: stageSize{W: 300, H: 200}, cols: [][]row{{{h: 50}}}}
	expanded := shape{size: stageSize{W: 300, H: 240}, cols: [][]row{{{h: 50}, {create: true, h: 36}}}}
	at := func(sh shape, h float32) stageFrame {
		return stageFrame{Size: sh.size, Rect: stageRect{W: 300, H: h}}
	}
	if shown := createOpacity(group, at(folded, 200), folded, m, false); shown != 0 {
		t.Fatalf("at rest the folded area should not show, shown %v", shown)
	}
	if shown := createOpacity(group, at(expanded, 200), expanded, m, true); shown != 0 {
		t.Fatalf("expansion should start from nothing, shown %v", shown)
	}
	if shown := createOpacity(group, at(expanded, 240), expanded, m, true); shown != 1 {
		t.Fatalf("expanded the area should wholly show, shown %v", shown)
	}
	if shown := createOpacity(group, at(folded, 240), folded, m, false); shown != 1 {
		t.Fatalf("the fold should start from whole, shown %v", shown)
	}
	// Halfway in height it half shows, either way; a quarter of the
	// way it gathers behind the growth, under a quarter shown.
	for _, shown := range []float32{
		createOpacity(group, at(expanded, 220), expanded, m, true),
		createOpacity(group, at(folded, 220), folded, m, false),
	} {
		if shown != 0.5 {
			t.Fatalf("halfway grown it should half show, shown %v", shown)
		}
	}
	for _, shown := range []float32{
		createOpacity(group, at(expanded, 210), expanded, m, true),
		createOpacity(group, at(folded, 210), folded, m, false),
	} {
		if shown <= 0 || shown >= 0.25 {
			t.Fatalf("a quarter grown it should show under a quarter, shown %v", shown)
		}
	}
	// Scaled down on its way elsewhere, the frame's height is read
	// back at the shape's own scale.
	scaled := stageFrame{Size: folded.size, Rect: stageRect{W: 150, H: 100}}
	if shown := createOpacity(group, scaled, folded, m, false); shown != 0 {
		t.Fatalf("a scaled card at rest should not show it, shown %v", shown)
	}
	inbox := block{group: &GroupItem{ID: "1", Name: "Inbox", Inbox: true}}
	if shown := createOpacity(inbox, at(expanded, 200), expanded, m, true); shown != 1 {
		t.Fatalf("the Inbox's area should always wholly show, shown %v", shown)
	}
}

func TestTheKeysExpandTheNewSheetArea(t *testing.T) {
	state, _, tester := onField(t, 1260, 800)
	state.field.chosen = "sheet:7"
	tester.Frame()
	settle(tester)
	if !shapeHasCreate(state.field.shownShape["group:2"]) {
		t.Fatal("the keys on a row of Novel should expand its new-sheet area")
	}
}

// While a selection stands, no card expands its new-sheet area:
// picking several groups in turn, the next group must not move
// from where it was aimed at. An area already expanded folds when
// the selection begins, and the card under the pointer stays
// folded after the selection goes until the pointer leaves and
// comes back. The Inbox's area stands through it all.
func TestASelectionKeepsTheCardsStill(t *testing.T) {
	state, _, tester := onField(t, 1260, 800)
	rest := cardHeight(state, "group:2")
	head, _ := tester.Find("Novel")
	tester.Move(head.X+head.W/2, head.Y+head.H/2)
	settle(tester)
	if cardHeight(state, "group:2") <= rest {
		t.Fatal("hovering should expand the card first")
	}
	// The selection begins with the pointer in the card, as a
	// Cmd-click on its head begins it: the area folds away.
	state.field.picked = []string{"group:2"}
	settle(tester)
	if shapeHasCreate(state.field.shownShape["group:2"]) {
		t.Fatal("a selection should fold the expanded area away")
	}
	if back := cardHeight(state, "group:2"); back != rest {
		t.Fatalf("the card should stand at its rest height under a selection: rest %v, now %v", rest, back)
	}
	if !shapeHasCreate(state.field.shownShape["group:1"]) {
		t.Fatal("the Inbox's area should stand under a selection")
	}
	// The keys on a row of it do not expand it either.
	state.field.chosen = "sheet:7"
	settle(tester)
	if shapeHasCreate(state.field.shownShape["group:2"]) {
		t.Fatal("the keys should not expand the area under a selection")
	}
	state.field.chosen = ""
	// The selection goes with the pointer still in the card: it
	// stays folded, so nothing moves under the pointer.
	state.field.picked = nil
	settle(tester)
	if shapeHasCreate(state.field.shownShape["group:2"]) {
		t.Fatal("letting the selection go should not expand the card under the pointer")
	}
	// Leaving and coming back expands it as before.
	tester.Move(10, 790)
	settle(tester)
	head, _ = tester.Find("Novel")
	tester.Move(head.X+head.W/2, head.Y+head.H/2)
	settle(tester)
	if !shapeHasCreate(state.field.shownShape["group:2"]) {
		t.Fatal("coming back to the card should expand its area again")
	}
}

// Pressing the field's blank ground lets a selection go, as
// Escape does; Escape still does.
func TestPressingTheBlankFieldLetsTheSelectionGo(t *testing.T) {
	state, _, tester := onField(t, 1260, 800)
	state.field.picked = []string{"group:2"}
	settle(tester)
	tester.ClickAt(160, 760)
	settle(tester)
	if len(state.field.picked) != 0 {
		t.Fatalf("pressing the blank field should let the selection go, picked %v", state.field.picked)
	}
	state.field.picked = []string{"group:2"}
	state.escapeField()
	if len(state.field.picked) != 0 {
		t.Fatalf("Escape should still let the selection go, picked %v", state.field.picked)
	}
}

// Hovering a card with room to spare under it expands its area
// without moving the field: the poise is struck on the folded
// reach, so the whole field does not lift for a hover.
func TestHoveringACardWithRoomDoesNotLiftTheField(t *testing.T) {
	state, _, tester := onField(t, 1260, 800)
	rest := state.field.poise.Y
	head, ok := tester.Find("Novel")
	if !ok {
		t.Fatal("Novel's head should show")
	}
	tester.Move(head.X+head.W/2, head.Y+head.H/2)
	settle(tester)
	if !shapeHasCreate(state.field.shownShape["group:2"]) {
		t.Fatal("hovering Novel's card should expand its new-sheet area")
	}
	if state.field.poise.Y != rest {
		t.Fatalf("expanding with room to spare should not move the field: poise %v, now %v", rest, state.field.poise.Y)
	}
	tester.Move(10, 790)
	settle(tester)
	if state.field.poise.Y != rest {
		t.Fatalf("folding should leave the field where it stood: poise %v, now %v", rest, state.field.poise.Y)
	}
}

// An expanded card that truly falls past the foot lifts the field
// by just the excess; one that fits, or one over the horizon
// clear of the top band, asks for nothing; folding asks for the
// folded lift again.
func TestRevealCreateLiftShiftsOnlyTheExcess(t *testing.T) {
	// Window 800 tall, top band 48, foot 24: a card under the
	// horizon standing 300 below it and 120 tall ends at 820 on
	// screen at lift 0, 44 past the foot at 776.
	rects := []stageRect{{X: 0, Y: 300, W: 200, H: 120}}
	if lift := revealCreateLift(0, 800, 48, 24, 0, rects, []int{0}); lift != 44 {
		t.Fatalf("a card past the foot should lift by just the excess: lift %v", lift)
	}
	// The same card folded, 76 tall, ends at 776 exactly: no shift.
	folded := []stageRect{{X: 0, Y: 300, W: 200, H: 76}}
	if lift := revealCreateLift(0, 800, 48, 24, 0, folded, []int{0}); lift != 0 {
		t.Fatalf("a card that fits should ask for no shift: lift %v", lift)
	}
	// Ample room under the card: no shift however tall it grows.
	roomy := []stageRect{{X: 0, Y: 100, W: 200, H: 200}}
	if lift := revealCreateLift(10, 800, 48, 24, 0, roomy, []int{0}); lift != 10 {
		t.Fatalf("a card with room to spare should not move the field: lift %v", lift)
	}
	// Over the horizon, a head 40 past the top band lowers the
	// field by just that.
	above := []stageRect{{X: 0, Y: -392, W: 200, H: 120}}
	if lift := revealCreateLift(0, 800, 48, 24, 0, above, []int{0}); lift != -40 {
		t.Fatalf("a card past the top band should lower by just the excess: lift %v", lift)
	}
}

// The folded reach the poise is struck on draws the expanded card
// and what is stacked beyond it back by the expansion alone.
func TestFoldedRectsDrawTheExpansionBack(t *testing.T) {
	rects := []stageRect{
		{X: 0, Y: 40, W: 200, H: 200},  // expanded, under the horizon
		{X: 0, Y: 254, W: 200, H: 100}, // stacked beyond it
		{X: 214, Y: 40, W: 200, H: 300},
	}
	folded := foldedRects(rects, map[int]float32{0: 44})
	if folded[0].H != 156 || folded[1].Y != 210 || folded[2] != rects[2] {
		t.Fatalf("folded rects should draw the expansion back: %v", folded)
	}
	if rects[0].H != 200 || rects[1].Y != 254 {
		t.Fatalf("the standing rects should be untouched: %v", rects)
	}
}

// A card that leaves sheets out ends in the row saying so, and its
// new-sheet area expands below that row on hover rather than being
// dropped among the rows the card has no room for. Pressing the
// area makes the sheet in the group; leaving folds it away, the
// more row standing through it all.
func TestATruncatedCardStillExpandsItsNewSheetArea(t *testing.T) {
	state, library := libraryState()
	library.extraSheets = 8
	library.desk = state
	state.ShowField()
	tester := ui.NewTester(state.View, 1260, 800)
	settle(tester)

	sh := state.field.shownShape["group:2"]
	if sh.more == 0 {
		t.Fatal("Novel's card should leave sheets out")
	}
	if shapeHasCreate(sh) {
		t.Fatal("the truncated card's area should be folded at rest")
	}
	rest := cardHeight(state, "group:2")
	head, ok := tester.Find("Novel")
	if !ok {
		t.Fatal("Novel's head should show")
	}
	tester.Move(head.X+head.W/2, head.Y+head.H/2)
	settle(tester)
	sh = state.field.shownShape["group:2"]
	if sh.more == 0 || !shapeHasCreate(sh) {
		t.Fatalf("hovering the truncated card should expand its area under the more row: more %v", sh.more)
	}
	rows := sh.cols[0]
	if last := rows[len(rows)-1]; !last.create {
		t.Fatal("the new-sheet area should end the truncated card")
	}
	if more := rows[len(rows)-2]; more.group != nil || more.entry != nil || more.create {
		t.Fatal("the more row should stand above the new-sheet area")
	}
	if grown := cardHeight(state, "group:2"); grown <= rest {
		t.Fatalf("the truncated card should stand taller expanded: rest %v, grown %v", rest, grown)
	}
	// Pressing the area below the more row makes the sheet in Novel.
	// The area is found by its access element: stage frames stand in
	// horizon-relative coordinates, not screen ones.
	area := ui.Rect{}
	for _, a := range tester.AccessAll() {
		if a.Name == "New sheet" && abs(a.Bounds.X-head.X) < 1 {
			area = a.Bounds
		}
	}
	if area.W == 0 {
		t.Fatal("the expanded new-sheet area should stand on screen")
	}
	tester.ClickAt(area.X+area.W/2, area.Y+area.H/2)
	settle(tester)
	made := false
	for _, call := range library.calls {
		if strings.HasPrefix(call, "new sheet 2 ") {
			made = true
		}
	}
	if !made {
		t.Fatalf("pressing the area should make a sheet in Novel, calls %v", library.calls)
	}
}

// The Inbox's area stands below the more row too when its card
// leaves sheets out: always, as it stands everywhere else.
func TestATruncatedInboxKeepsItsNewSheetArea(t *testing.T) {
	state, _ := libraryState()
	m := blockMetrics{scale: 16, k: 1, col: 300, pad: 6, head: 36, headGap: 6, rowGap: 4, tall: 150, groupRow: 40, control: 36}
	inbox := block{group: &GroupItem{ID: "1", Name: "Inbox", Inbox: true, Count: 4}}
	for i := range 4 {
		inbox.entries = append(inbox.entries, entry{sheet: SheetItem{ID: string(rune('a' + i)), Title: "Sheet"}})
	}
	sh := inbox.shape(state, nil, m)
	if sh.more == 0 {
		t.Fatal("the Inbox's card should leave sheets out at this height")
	}
	rows := sh.cols[0]
	if last := rows[len(rows)-1]; !last.create {
		t.Fatal("the Inbox's area should end its truncated card")
	}
	if more := rows[len(rows)-2]; more.group != nil || more.entry != nil || more.create {
		t.Fatal("the more row should stand above the Inbox's area")
	}
}
