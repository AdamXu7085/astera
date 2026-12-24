package shell

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

// settingsState is the field with the app's settings behind it.
func settingsState(t *testing.T) (*State, *fakeSettings, *ui.Tester) {
	t.Helper()
	state, _, tester := onField(t, 1260, 850)
	settings := &fakeSettings{tall: 40}
	state.AppSettings = settings
	settle(tester)
	return state, settings, tester
}

// The settings button puts the settings in the field: the categories
// listing their sections, as groups list their sheets; a section pressed
// opens its category, every section live, in its order; words
// find sections directly, and pressed again the field goes back to the
// library.
func TestTheSettingsStandInTheField(t *testing.T) {
	state, settings, tester := settingsState(t)
	if err := tester.Click("Show settings"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	top := []string{"settings-cat:Appearance", "settings-cat:Editor", "settings-cat:Keymap"}
	if got := shownBlocks(state); !slices.Equal(got, top) {
		t.Fatalf("The field should show the categories, but shows %v.", got)
	}
	if !tester.Focused("Search") || state.pillPlaceholder() != "Search Settings" {
		t.Fatal("The pill should take the keys to find a setting.")
	}
	if _, ok := tester.Find("Tag"); ok {
		t.Fatal("The settings should be found by their words alone, no filters offered.")
	}

	// A section pressed opens its category, in its order.
	if err := tester.Click("Pages"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if got := shownBlocks(state); !slices.Equal(got, []string{"settings:Keymap/Keys", "settings:Keymap/Pages"}) {
		t.Fatalf("Pressing a section should open its category in its order, but shows %v.", got)
	}
	// Removing the category's ribbon steps back up to the top.
	if err := tester.Click("Remove Keymap"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if got := shownBlocks(state); !slices.Equal(got, top) {
		t.Fatalf("Removing the ribbon should return to the top, but shows %v.", got)
	}

	// A category's head opens it from its first section.
	if err := tester.Click("Keymap"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if got := shownBlocks(state); !slices.Equal(got, []string{"settings:Keymap/Keys", "settings:Keymap/Pages"}) {
		t.Fatalf("Clicking a category head should show its sections in order, but shows %v.", got)
	}
	if err := tester.Click("Remove Keymap"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	tester.Type("key")
	settle(tester)
	if got := shownBlocks(state); !slices.Equal(got, []string{"settings:Keymap/Keys"}) {
		t.Fatalf("The words should narrow the sections, but the field shows %v.", got)
	}
	away := settings.away
	if err := tester.Click("Home"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if state.InSettings() || slices.ContainsFunc(shownBlocks(state), func(id string) bool { return strings.HasPrefix(id, "settings") }) {
		t.Fatalf("Pressed again, the field should go back to the library: %v.", shownBlocks(state))
	}
	if settings.away == away {
		t.Fatal("The settings should be told the field no longer shows them.")
	}
}

// A section pressed further in its category opens it in its order, the
// field never reordered by what was pressed: the section is brought into
// view and marked as it arrives.
func TestASectionPressedArrivesWhereItStands(t *testing.T) {
	state, _, tester := settingsState(t)
	state.ShowSettings()
	settle(tester)
	if err := tester.Click("Markdown"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(50 * time.Millisecond)
	tester.Frame()
	tester.Frame()
	if state.arrivalAt("settings:Editor/Markdown", tester.Now()) <= 0 {
		t.Fatal("Opened, Markdown should be marked as it arrives.")
	}
	settle(tester)
	if got := shownBlocks(state); !slices.Equal(got, []string{"settings:Editor/Pairs", "settings:Editor/Markdown"}) {
		t.Fatalf("Opened, the editor's sections should keep their order: %v.", got)
	}
}

// The Settings command brings the field up on the settings from the desk.
func TestTheSettingsCommandShowsThemFromTheDesk(t *testing.T) {
	state, _, tester := settingsState(t)
	state.ShowDesk()
	settle(tester)
	state.ShowSettings()
	settle(tester)
	if state.OnDesk() || !state.InSettings() {
		t.Fatal("The settings should come up in the field.")
	}
}

// Opening a category moves the field as any change of the query does,
// though its live cards stand in wider columns.
func TestOpeningASettingsCategoryMoves(t *testing.T) {
	state, _, tester := settingsState(t)
	state.ShowSettings()
	settle(tester)
	if err := tester.Click("Keymap"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Advance(16 * time.Millisecond)
	tester.Frame()
	tester.Advance(48 * time.Millisecond)
	tester.Frame()
	if slices.Equal(state.field.drawn, state.field.rest) {
		t.Fatal("Opening a category should move the field, not stand it at once.")
	}
}

// A category opened and closed again leaves the pill where it stood over
// the categories, even while it holds the keys: what holds it in the
// window while the category is open lets go as it closes.
func TestAClosedCategoryBringsThePillBack(t *testing.T) {
	state, _, tester := onField(t, 420, 700)
	state.AppSettings = &fakeSettings{tall: 600}
	settle(tester)
	if err := tester.Click("Show settings"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	before, _ := tester.Find("Search")
	if err := tester.Click("Keymap"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	opened, _ := tester.Find("Search")
	if err := tester.Click("Remove Keymap"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	after, _ := tester.Find("Search")
	if !tester.Focused("Search") || opened.Y == before.Y || after.Y != before.Y {
		t.Fatalf("Closed, the pill should stand again at %v (held at %v while open), not %v.", before.Y, opened.Y, after.Y)
	}
}

// A control works on the first click even though the pill loses focus on press.
func TestClickingSettingsCategoryAllowsDirectFirstClick(t *testing.T) {
	state, _, tester := onField(t, 1260, 850)
	settings := &fakeSettings{tall: 80, showTheme: true}
	state.AppSettings = settings
	settle(tester)

	if err := tester.Click("Show settings"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if err := tester.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if !tester.Focused("Search") {
		t.Fatal("Clicking Appearance should leave Search focused.")
	}
	appPill, _ := tester.Find("Search")

	// Simulate a normal human press-hold-release on Choose Theme while Search
	// is still focused: blurring Search on press must not jump the card away.
	themeBtn, ok := tester.Find("Choose Theme")
	if !ok {
		t.Fatal("Choose Theme control should be present.")
	}
	cx, cy := themeBtn.X+themeBtn.W/2, themeBtn.Y+themeBtn.H/2
	tester.Press(cx, cy)
	tester.Frame()
	tester.Advance(40 * time.Millisecond)
	tester.Frame()
	tester.Release(cx, cy)
	settle(tester)
	if settings.themeClicks != 1 {
		t.Fatalf("First click on Choose Theme should activate directly (clicks=%d).", settings.themeClicks)
	}
	if blurredPill, _ := tester.Find("Search"); abs(blurredPill.Y-appPill.Y) > 0.5 {
		t.Fatalf("Blurring Search inside Appearance should not jump pill Y (%v -> %v).", appPill.Y, blurredPill.Y)
	}
}

func TestSettingsCategoriesShareTopSearchAndFitThreeColumns(t *testing.T) {
	state, settings, tester := settingsState(t)
	settings.showTheme = true
	state.ShowSettings()
	settle(tester)
	var searchY float32
	for i, category := range []string{"Appearance", "Editor", "Keymap"} {
		if err := tester.Click(category); err != nil {
			t.Fatal(err)
		}
		settle(tester)
		pill, ok := tester.Find("Search")
		if !ok || pill.Y >= 850/4 {
			t.Fatalf("%s: expected Search near the top, got %v", category, pill)
		}
		if i == 0 {
			searchY = pill.Y
		} else if abs(pill.Y-searchY) > 0.5 {
			t.Fatalf("%s: Search Y = %v, want %v", category, pill.Y, searchY)
		}
		cards := state.field.rest
		columns := min(3, len(cards))
		for j, frame := range cards {
			r := frame.Rect
			if state.field.base+r.Y < pill.Y+pill.H {
				t.Fatalf("%s: card %s should stand below Search, got %v", category, frame.ID, r)
			}
			if j < columns {
				if r.Y != cards[0].Rect.Y || (j > 0 && r.X <= cards[j-1].Rect.X+cards[j-1].Rect.W) {
					t.Fatalf("%s: first %d cards should start across one row: %v", category, columns, cards)
				}
			} else if previous := cards[j-columns].Rect; r.X != previous.X || r.Y <= previous.Y+previous.H {
				t.Fatalf("%s: card %s should stack under the preceding card in its column: %v", category, frame.ID, r)
			}
		}
		if err := tester.Click("Remove " + category); err != nil {
			t.Fatal(err)
		}
		settle(tester)
	}
}

func TestSettingsCategoryRibbonSplitsFromTheTopRibbon(t *testing.T) {
	state, _, tester := settingsState(t)
	state.ShowSettings()
	settle(tester)
	start, ok := tester.Find("Remove Settings")
	pill, _ := tester.Find("Search")
	if !ok || start.Y+start.H >= pill.Y {
		t.Fatalf("Settings should be above Search: label=%v, search=%v", start, pill)
	}
	if err := tester.Click("Editor"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	initial, _ := tester.Find("Remove Settings")
	if abs(initial.X-start.X) > 1 {
		t.Fatalf("The split should start at the original label: %v -> %v", start, initial)
	}
	if _, visible := tester.Find("Remove Editor"); visible {
		t.Fatal("The category label should start inside the Settings capsule with its text hidden.")
	}
	tester.Advance(80 * time.Millisecond)
	tester.Frame()
	moving, _ := tester.Find("Remove Settings")
	settle(tester)
	parent, _ := tester.Find("Remove Settings")
	child, ok := tester.Find("Remove Editor")
	pill, _ = tester.Find("Search")
	if !ok || child.X <= parent.X || child.Y != parent.Y || child.Y+child.H >= pill.Y {
		t.Fatalf("The category should end to the right of Settings above Search: parent=%v, category=%v, search=%v", parent, child, pill)
	}
	if moving.X >= start.X || moving.X <= parent.X {
		t.Fatalf("Settings should move outward as the category emerges: start=%v, moving=%v, end=%v", start, moving, parent)
	}
	settingsButton, hasSettings := tester.AccessByRole(ui.RoleButton, "Settings")
	categoryButton, hasCategory := tester.AccessByRole(ui.RoleButton, "Editor")
	if !hasSettings || !hasCategory {
		t.Fatal("Both capsule buttons should be accessible after the split.")
	}
	right := settingsButton.Bounds.X + settingsButton.Bounds.W
	if gap := categoryButton.Bounds.X - right; abs(gap-settingsRibbonGap) > 0.5 {
		t.Fatalf("The settings capsule gap should be %v DIPs, got %v.", settingsRibbonGap, gap)
	}
	x := int((right + categoryButton.Bounds.X) / 2)
	y := settingsButton.Bounds.Y
	mid := int(y + settingsButton.Bounds.H/2)
	img := tester.Image()
	bridge := img.RGBAAt(x, mid)
	if bridge == img.RGBAAt(x, int(y+1)) || bridge == img.RGBAAt(int(right-3), mid) {
		t.Fatalf("The resting bridge should have its own tint between the two capsules, got %v.", bridge)
	}
}

func TestClosingASettingsCategoryRetractsItsRibbon(t *testing.T) {
	for _, trigger := range []string{"Close button", "Escape"} {
		t.Run(trigger, func(t *testing.T) {
			state, _, tester := settingsState(t)
			state.ShowSettings()
			settle(tester)
			start, _ := tester.Find("Remove Settings")
			if err := tester.Click("Editor"); err != nil {
				t.Fatal(err)
			}
			settle(tester)
			open, _ := tester.Find("Remove Settings")
			category, ok := tester.AccessByRole(ui.RoleButton, "Editor")
			if !ok {
				t.Fatal("The category ribbon should be visible when open.")
			}
			if trigger == "Escape" {
				tester.Key(0, ui.KeyEscape)
			} else if err := tester.Click("Remove Editor"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if got := state.FieldQuery(); got != "$settings" {
				t.Fatalf("Closing should return to Settings immediately, got %q.", got)
			}
			first, _ := tester.Find("Remove Settings")
			if abs(first.X-open.X) > 1 {
				t.Fatalf("The parent ribbon should start at the open position: %v -> %v.", open, first)
			}
			if _, accessible := tester.AccessByRole(ui.RoleButton, "Remove Editor"); accessible {
				t.Fatal("The outgoing category should stop accepting input as soon as it closes.")
			}
			img := tester.Image()
			right := int(category.Bounds.X + category.Bounds.W)
			y := int(first.Y + first.H/2)
			if img.RGBAAt(right-4, y) == img.RGBAAt(right+8, y) {
				t.Fatal("The category capsule should still be painted at the start of the return.")
			}
			tester.Advance(80 * time.Millisecond)
			tester.Frame()
			moving, _ := tester.Find("Remove Settings")
			settle(tester)
			end, _ := tester.Find("Remove Settings")
			if moving.X <= open.X || moving.X >= end.X || state.field.settingsPair.category.text != "" {
				t.Fatalf("Settings should glide back as the category retracts: start=%v, moving=%v, end=%v.", open, moving, end)
			}
			if trigger == "Escape" {
				root, _ := tester.AccessByRole(ui.RoleButton, "Settings")
				pill, _ := tester.Find("Search")
				if _, keyShown := tester.Find("Key"); keyShown ||
					abs(root.Bounds.X+root.Bounds.W/2-pill.X-pill.W/2) > 0.5 {
					t.Fatalf("Escape should close the Key offer and center Settings above Search: %v, %v.", root.Bounds, pill)
				}
			} else if abs(end.X-start.X) > 0.5 {
				t.Fatalf("The close button should return Settings beside Key: start=%v, end=%v.", start, end)
			}
		})
	}
}

func TestSettingsRibbonJoinCurvesInward(t *testing.T) {
	var path ui.Path
	appendRibbonJoin(&path, ui.Rect{W: 80, H: 28}, ui.Rect{X: 84, W: 90, H: 28})
	for _, y := range []float32{5, 23} {
		if !path.Contains(77, y) || path.Contains(82, y) || !path.Contains(87, y) {
			t.Fatalf("The edge should curve inward between the two capsule shoulders at y=%v.", y)
		}
	}
	if path.Contains(82, 6.25) || path.Contains(82, 21.75) {
		t.Fatal("The upper and lower edges should bow a little more toward the center.")
	}
	if !path.Contains(82, 14) {
		t.Fatal("The center of the bridge should stay connected.")
	}
}

// Entering settings or opening any live settings subview widens the cards
// without shifting the field lane's controls.
func TestFieldLaneControlsStayPutAcrossSettingsSubviews(t *testing.T) {
	_, _, tester := settingsState(t)
	home0, _ := tester.Find("Home")
	trash0, _ := tester.Find("Show Trash")
	settings0, _ := tester.Find("Show settings")

	checkSteady := func(phase string, settingsLabel string) {
		tester.Move(700, 120)
		settle(tester)
		home, _ := tester.Find("Home")
		trash, _ := tester.Find("Show Trash")
		settings, _ := tester.Find(settingsLabel)
		if home != home0 || trash != trash0 || settings != settings0 {
			t.Fatalf("%s shifted lane buttons: home=%v (want %v) trash=%v (want %v) settings=%v (want %v)",
				phase, home, home0, trash, trash0, settings, settings0)
		}
		if _, ok := tester.Find("Kept searches"); ok {
			t.Fatalf("%s restored the retired kept shelf", phase)
		}
	}

	if err := tester.Click("Show settings"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	checkSteady("settings top", "Show settings")

	if err := tester.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	checkSteady("settings subview Appearance", "Show settings")

	if err := tester.Click("Remove Appearance"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	tester.Type("key")
	settle(tester)
	checkSteady("settings live search", "Show settings")
}

// A category scrolled in and closed, and opened again, moves the pill
// straight to where it stands, each way, even with a saved scroll position.
func TestTheScrollRememberedGoesAlongTheChange(t *testing.T) {
	for _, times := range []int{12, 1} {
		scrollRememberedGoesAlong(t, times)
	}
}

func scrollRememberedGoesAlong(t *testing.T, times int) {
	t.Helper()
	state, _, tester := onField(t, 420, 700)
	state.AppSettings = &fakeSettings{tall: 600, showTheme: true}
	settle(tester)
	if err := tester.Click("Show settings"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if err := tester.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	pinned, _ := tester.Find("Search")
	for range times {
		tester.Scroll(210, 400, 0, 40)
		tester.Frame()
	}
	tester.Scroll(210, 400, 0, 0)
	settle(tester)
	if state.field.scroll < 20 {
		t.Fatalf("The category should have scrolled, but went %v (%v..%v, %v).", state.field.scroll, state.field.lo, state.field.hi, shownBlocks(state))
	}
	scrolled, _ := tester.Find("Search")
	if abs(scrolled.Y-pinned.Y) > 0.5 {
		t.Fatalf("Scrolling shifted Search from %v to %v.", pinned.Y, scrolled.Y)
	}
	straight := func(press, how string) {
		t.Helper()
		start, _ := tester.Find("Search")
		if err := tester.Click(press); err != nil {
			t.Fatal(err)
		}
		ys := []float32{start.Y}
		for range 60 {
			tester.Advance(16 * time.Millisecond)
			tester.Frame()
			pill, _ := tester.Find("Search")
			ys = append(ys, pill.Y)
		}
		end := ys[len(ys)-1]
		direction := float32(1)
		if end < ys[0] {
			direction = -1
		}
		furthest := ys[0] * direction
		for i := 1; i < len(ys); i++ {
			if ys[i]*direction < furthest-0.5 {
				t.Fatalf("%s, the pill should go straight from %v to %v, but went back: %v.", how, ys[0], end, ys)
			}
			furthest = max(furthest, ys[i]*direction)
			if abs(ys[i]-ys[i-1]) > abs(end-ys[0])/2+1 {
				t.Fatalf("%s, the pill should not leap, but went %v to %v: %v.", how, ys[i-1], ys[i], ys)
			}
		}
	}
	straight("Remove Appearance", "Closed")
	straight("Appearance", "Opened again")
}

// Words written in the pill and taken away quickly move the pill and the
// cards from the frame after each, though the sections they find measure
// themselves over the frames that follow: the change goes on toward where
// they come to stand from where they are drawn, never standing still while
// they measure, nor leaping as they do.
func TestWordsTakenAwayQuicklyMoveWithoutStandingOrLeaping(t *testing.T) {
	state, _, tester := onField(t, 1260, 850)
	state.AppSettings = &fakeSettings{tall: 240, grow: 24, showTheme: true}
	settle(tester)
	if err := tester.Click("Show settings"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	pillY := func() float32 {
		pill, _ := tester.Find("Search")
		return pill.Y
	}
	// Where each card is drawn in the field, by id.
	drawn := func() map[string]stageRect {
		at := map[string]stageRect{}
		for _, fr := range state.field.drawn {
			r := fr.Rect
			r.X += state.field.poise.X
			r.Y += state.field.origin.Y
			at[fr.ID] = r
		}
		return at
	}
	// A leap is a step far longer than the one before it, of the card or
	// of the pill.
	type step struct{ x, y float32 }
	leaps := func(what string, was, now, next step) {
		t.Helper()
		before, after := max(abs(now.x-was.x), abs(now.y-was.y)), max(abs(next.x-now.x), abs(next.y-now.y))
		if after > 2*before+6 {
			t.Errorf("%q: %s should go on as it went, not leap %v after going %v.", state.FieldQuery(), what, after, before)
		}
	}
	for _, write := range []func(){
		func() { tester.Type("m") },
		func() { tester.Type("o") },
		func() { tester.Key(0, ui.KeyBackspace) },
		func() { tester.Key(0, ui.KeyBackspace) },
	} {
		before := pillY()
		write()
		ys := []float32{before}
		frames := []map[string]stageRect{drawn()}
		for range 8 {
			tester.Advance(16 * time.Millisecond)
			ys = append(ys, pillY())
			frames = append(frames, drawn())
		}
		// From the frame after the change, which stands where it was.
		for i := 3; i < len(frames); i++ {
			leaps("the pill", step{0, ys[i-2]}, step{0, ys[i-1]}, step{0, ys[i]})
			for id, r := range frames[i] {
				a, okA := frames[i-2][id]
				b, okB := frames[i-1][id]
				if okA && okB {
					leaps(id, step{a.X, a.Y}, step{b.X, b.Y}, step{r.X, r.Y})
				}
			}
		}
		if ys[2] == ys[4] && ys[len(ys)-1] != ys[2] {
			t.Fatalf("%q: the pill should move as the sections measure themselves, but stood: %v.", state.FieldQuery(), ys)
		}
	}
}

// $key passes the shortcut it names on to the settings, apart from the
// words.
func TestKeyFindsSettingsByTheirShortcut(t *testing.T) {
	state, _, _ := settingsState(t)
	scope, find := state.settingsScope("$settings $in:Keymap $key:⌘K close")
	if scope != "Keymap" || find != (SettingsFind{Words: "close", Key: "⌘K"}) {
		t.Fatalf("scope %q, find %#v", scope, find)
	}
}

// The Key filter stays beside the settings path while cards scroll under the pill.
func TestTheKeyRibbonStaysAsThePillSticks(t *testing.T) {
	state, settings, tester := settingsState(t)
	settings.tall = 3000
	if err := tester.Click("Show settings"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if err := tester.Click("Keymap"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if err := tester.Click("Search"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	for range 20 {
		tester.Scroll(600, 600, 0, 60)
		tester.Frame()
	}
	settle(tester)
	if state.field.stuck < 0.99 || state.field.stuckFoot {
		t.Fatalf("The pill should stand stuck at the top, but stands %v so (foot %v).", state.field.stuck, state.field.stuckFoot)
	}
	if !state.field.open {
		t.Fatal("Scrolling should leave the pill open.")
	}
	key, ok := tester.Find("Key")
	category, _ := tester.Find("Keymap")
	if !ok || abs(key.Y-category.Y) > 0.5 || key.X < category.X+category.W {
		t.Fatalf("Key should stay to the right of Keymap when scrolled: key=%v, category=%v.", key, category)
	}
}

func TestSettingsKeyRibbonKeepsTheCardHeadingsClear(t *testing.T) {
	state, _, tester := settingsState(t)
	state.ShowSettings()
	settle(tester)
	if err := tester.Click("Editor"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	key, keyOK := tester.Find("Key")
	category, categoryOK := tester.Find("Editor")
	root, rootOK := tester.Find("Settings")
	pill, pillOK := tester.Find("Search")
	if !keyOK || !categoryOK || !rootOK || !pillOK || abs(key.Y-category.Y) > 0.5 ||
		root.X+root.W > category.X || category.X+category.W > key.X || key.Y+key.H > pill.Y {
		t.Fatalf("Expected Settings, Editor, and Key in order above Search: %v, %v, %v, %v.", root, category, key, pill)
	}
	if len(state.field.drawn) == 0 {
		t.Fatal("Expected visible settings cards.")
	}
	if cardTop := state.field.origin.Y + state.field.drawn[0].Rect.Y; cardTop <= state.field.backdrop {
		t.Fatalf("The top card should clear the search backdrop: top=%v, backdrop=%v.", cardTop, state.field.backdrop)
	}
}

// Key pressed open, the pill takes a shortcut pressed as the key's value,
// the menu's keys standing down meanwhile, while what is typed still
// writes; closed, the menu has its keys back.
func TestPressingAShortcutFindsItsActions(t *testing.T) {
	state, settings, tester := settingsState(t)
	if err := tester.Click("Show settings"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if err := tester.Click("Key"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if !settings.pressing || state.pillPlaceholder() != "Press keys…" {
		t.Fatalf("Key open should take the keys pressed (%v), saying %q.", settings.pressing, state.pillPlaceholder())
	}
	tester.Key(ui.Cmd, ui.KeyK)
	settle(tester)
	name, _ := settings.KeyName(ui.Cmd, ui.KeyK)
	if !slices.ContainsFunc(state.field.conditions, func(c string) bool { return strings.Contains(c, name) }) {
		t.Fatalf("The chord pressed should be the key's value, but the query holds %v.", state.field.conditions)
	}
	tester.Type("q")
	settle(tester)
	if state.field.words != "q" {
		t.Fatalf("Typing should still write, but the pill holds %q.", state.field.words)
	}
	for i := 0; i < 3 && state.field.opened != nil; i++ {
		tester.Key(0, ui.KeyEscape)
		settle(tester)
	}
	if settings.pressing {
		t.Fatal("Key closed, the menu should have its keys back.")
	}
}

func TestTheSettingsCannotBeListed(t *testing.T) {
	state, _, tester := settingsState(t)
	if err := tester.Click("Show settings"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if state.Verb(VerbViewList).Enabled {
		t.Fatal("The settings have no list, so the view should not turn.")
	}
	if _, ok := tester.Find("View as List"); !ok {
		t.Fatal("The switch should still stand in the settings, dimmed.")
	}
	_ = tester.Click("View as List")
	settle(tester)
	if state.listed() || state.field.lists[state.place()] {
		t.Fatal("A press on the dimmed switch should list nothing.")
	}
}

// A ribbon's × pressed while the pill still glides from the change before,
// the pointer held still as it goes, takes the ribbon away: the press is
// the pointer's, wherever the ribbon has gone by its release.
func TestARibbonPressedAsItGlidesIsTaken(t *testing.T) {
	state, _, tester := settingsState(t)
	if err := tester.Click("Show settings"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if err := tester.Click("Keymap"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if err := tester.Click("Remove Keymap"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(16 * time.Millisecond)
	tester.Frame()
	r, ok := tester.Find("Remove Settings")
	if !ok {
		t.Fatal("no × on the settings' ribbon")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tester.Press(x, y)
	for range 5 {
		tester.Advance(16 * time.Millisecond)
		tester.Frame()
	}
	if moved, _ := tester.Find("Remove Settings"); moved == r {
		t.Fatal("the ribbon should still be gliding while it is pressed")
	}
	tester.Release(x, y)
	settle(tester)
	if state.InSettings() {
		t.Fatalf("one press on the × should take the settings away: %v", state.field.conditions)
	}
}

// wordySettings are fakeSettings whose sections are full of words, for
// what passes under the pill to show.
type wordySettings struct{ *fakeSettings }

func (w wordySettings) SectionView(c *ui.Context, _ theme.Theme, id string, _ SettingsFind) {
	for i := range 30 {
		ui.Text(c, fmt.Sprintf("%s row %d — words that run across the card", id, i))
	}
}

// keyValuesOffered is the settings, full of words, with Key open and one
// of its 40 values taken, in a window 760 by 940.
func keyValuesOffered(t *testing.T) (*State, *ui.Tester) {
	t.Helper()
	state, library, tester := onField(t, 760, 940)
	for i := range 40 {
		library.keys = append(library.keys, fmt.Sprintf("⌘%c%d", 'A'+i%26, i/26))
	}
	state.AppSettings = wordySettings{&fakeSettings{}}
	settle(tester)
	if err := tester.Click("Show settings"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if err := tester.Click("Key"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	tester.Key(ui.Cmd, ui.KeyK)
	settle(tester)
	return state, tester
}

// showThrough is how far the field shows through over the values'
// farthest row, off by off: across the card, where the words would show
// between the ribbons, the most any pixel there is lighter or darker than
// most of them.
func showThrough(t *testing.T, tester *ui.Tester, off float32) float64 {
	t.Helper()
	more, ok := tester.Find("17 more")
	if !ok {
		t.Fatalf("The values should be offered: %v", tester.Texts())
	}
	img := tester.Image()
	var lums []float64
	for y := int(more.Y-off) - 7; y < int(more.Y-off); y++ {
		for x := 110; x < 600; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			lums = append(lums, (0.2126*float64(r)+0.7152*float64(g)+0.0722*float64(b))/0xffff)
		}
	}
	ground := slices.Sorted(slices.Values(lums))[len(lums)/2]
	var most float64
	for _, l := range lums {
		most = max(most, abs64(l-ground))
	}
	return most
}

// Stuck at the top with a key's values offered below it, the field
// passing under them is covered as far as the farthest row: the words of
// the settings under it do not show through between the ribbons.
func TestValuesBelowTheTopSettingsPillStandOnItsGround(t *testing.T) {
	state, tester := keyValuesOffered(t)
	before, _ := tester.Find("Search")
	for range 15 {
		tester.Scroll(380, 470, 0, 30)
		tester.Frame()
	}
	settle(tester)
	if state.field.stuck < 0.99 || state.field.stuckFoot || state.field.opened == nil {
		t.Fatalf("The open pill should stand stuck at the top, but stands %v so (foot %v).", state.field.stuck, state.field.stuckFoot)
	}
	pill, _ := tester.Find("Search")
	more, ok := tester.Find("17 more")
	if !ok || more.Y <= pill.Y+pill.H || abs(pill.Y-before.Y) > 0.5 {
		t.Fatalf("Search should hold at %v with the values below it, got Search %v and values %v.", before, pill, more)
	}
	if most := showThrough(t, tester, 1); most > 0.12 {
		t.Fatalf("The words under the farthest values show through by %.2f.", most)
	}
}

func abs64(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
