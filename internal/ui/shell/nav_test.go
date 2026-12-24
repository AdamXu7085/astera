package shell

import (
	"slices"
	"strings"
	"testing"

	"github.com/caelyreth/incipit/internal/ui/components"
)

// The places stand together in one capsule at the left edge, centred
// down the window: Home, the desk, the trash and the settings, in that
// order, in one line, clear of the field the lane leaves room for.
func TestThePlacesStandInOneCapsuleAtTheLeft(t *testing.T) {
	_, _, tester := onField(t, 1260, 850)
	var last float32 = -1
	for _, label := range []string{"Home", "Desk", "Show Trash", "Show settings"} {
		item, ok := tester.Find(label)
		if !ok {
			t.Fatalf("%q should stand in the capsule", label)
		}
		if item.Y <= last {
			t.Fatalf("the capsule reads Home, Desk, Trash, Settings downward: %q at %v", label, item)
		}
		last = item.Y
		// Centred in the lane, its inset the corner padding, and grown
		// or not it ends before the field begins.
		if item.X < 4 || item.X+item.W > laneWidth {
			t.Fatalf("%q should stand within the lane: %v", label, item)
		}
	}
	home, _ := tester.Find("Home")
	settings, _ := tester.Find("Show settings")
	if mid := (home.Y + settings.Y + settings.H) / 2; abs(mid-425) > 1 {
		t.Fatalf("the capsule should stand centred down the window: middle %v", mid)
	}
}

// The filled place stands centred in the capsule, the rim and the
// padding from either edge alike, at rest and grown under the
// pointer: an item laid out from the capsule's outer edge would
// stand the rim's width off-centre (components.Rim).
func TestTheFilledPlaceStandsCentredInTheCapsule(t *testing.T) {
	for _, hover := range []float32{0, 1} {
		g := navCapsuleGeom(1260, 850, 1, hover)
		left := components.Rim + g.pad
		right := g.w - (left + g.item)
		if abs(left-right) > 0.01 {
			t.Fatalf("hover %v: the fill should stand centred, %v from the left and %v from the right", hover, left, right)
		}
		top := components.Rim + g.home
		bottom := g.h - (components.Rim + g.settings + g.item)
		if abs(top-bottom) > 0.01 {
			t.Fatalf("hover %v: the capsule's ends should match, %v over Home and %v under Settings", hover, top, bottom)
		}
	}
}

// One place at a time is the capsule's: Home at the library root, the
// trash in the trash, the settings in the settings, the desk at the
// desk — and none of them in a group, a search or the commands, where
// Home would be a false fill.
func TestOnePlaceAtATimeIsTheCapsules(t *testing.T) {
	state, _, tester := onField(t, 1260, 850)
	if state.navPlace() != navHome {
		t.Fatal("at the library root, Home should stand filled")
	}
	for _, q := range []string{"$in:Novel", "chapter", ">"} {
		state.SetFieldQuery(q)
		if state.navPlace() != navNone {
			t.Fatalf("at %q no place should stand filled", q)
		}
	}
	state.SetFieldQuery("")
	settle(tester)
	if err := tester.Click("Show Trash"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if state.navPlace() != navTrash {
		t.Fatal("in the trash, the trash should stand filled")
	}
	if err := tester.Click("Home"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if state.navPlace() != navHome || state.FieldQuery() != "" {
		t.Fatal("Home pressed should come back to the root")
	}
	if err := tester.Click("Show settings"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if state.navPlace() != navSettings {
		t.Fatal("in the settings, the settings should stand filled")
	}
	// At the desk the desk is the window's place, whatever the field
	// under it shows — but the capsule itself has gone away with the
	// field, so writing is left alone; coming back, it stands again
	// with Home filled.
	if err := tester.Click("Home"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if err := tester.Click("Chapter"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if !state.OnDesk() || state.navPlace() != navDesk {
		t.Fatal("at the desk, the desk should be the window's place")
	}
	for _, label := range []string{"Home", "Desk", "Show Trash", "Show settings"} {
		if r, ok := tester.Find(label); ok && r.X < 60 {
			t.Fatalf("at the desk the capsule should be away: %q still stands", label)
		}
	}
	state.returnToField()
	settle(tester)
	if state.OnDesk() || state.navPlace() != navHome {
		t.Fatal("coming back from the desk should stand home")
	}
	if _, ok := tester.Find("Home"); !ok {
		t.Fatal("back on the field the capsule should stand again")
	}
}

// The capsule's desk is never a dead grey: pressed with nothing open
// on it, a new sheet is made on it, as pressing the empty resting
// desk always did; with a sheet open, pressed it brings the desk up.
// No count stands on it either way: the field's open marks say which
// sheets are on the desk already.
func TestTheCapsulesDeskMakesASheetWhenEmpty(t *testing.T) {
	state, library, tester := onField(t, 1260, 850)
	open := state.Open
	state.Open = nil
	settle(tester)
	if err := tester.Click("Desk"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if !slices.ContainsFunc(library.calls, func(c string) bool {
		return strings.HasPrefix(c, "new sheet ")
	}) {
		t.Fatalf("the empty desk pressed should make a sheet on it: %v", library.calls)
	}
	state.Open = open
	settle(tester)
	if _, ok := tester.Find("Desk"); !ok {
		t.Fatal("the desk should stand in the capsule")
	}
	if err := tester.Click("Desk"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if !state.OnDesk() {
		t.Fatal("the desk pressed should bring the desk up")
	}
}

// The pointer on the capsule, it grows a little in place — about its
// centre, nothing else moving — and settles back as the pointer leaves.
// The growth is a feeling, not a sight: a few percent at most.
func TestTheCapsuleGrowsALittleUnderThePointer(t *testing.T) {
	if navHoverGrow < 0.025 || navHoverGrow > 0.035 {
		t.Fatalf("the growth should be felt, not seen: %v", navHoverGrow)
	}
	_, _, tester := onField(t, 1260, 850)
	home, _ := tester.Find("Home")
	rest := home.W
	tester.Move(home.X+home.W/2, home.Y+home.H/2)
	settle(tester)
	grown, _ := tester.Find("Home")
	if grown.W < rest*(1+navHoverGrow*0.8) || grown.W > rest*1.04 {
		t.Fatalf("under the pointer the capsule should grow a little, and only a little: %v to %v", rest, grown.W)
	}
	if abs((grown.X+grown.W/2)-(home.X+home.W/2)) > 1 {
		t.Fatalf("it should grow about its centre, not drift: %v to %v", home, grown)
	}
	tester.Move(700, 120)
	settle(tester)
	back, _ := tester.Find("Home")
	if abs(back.W-rest) > 0.5 {
		t.Fatalf("the pointer gone, it should settle back: %v to %v", grown.W, back.W)
	}
}

// Growing under the pointer, the capsule lifts: a shadow counted
// from the same hover as the growth, nothing at rest, faint and
// pooled below at full lift, and gone again as the pointer leaves
// — the one shadow in a flat app, felt rather than seen.
func TestTheCapsuleLiftsOnAFaintShadowUnderThePointer(t *testing.T) {
	if fall, blur, spread, alpha := navLiftShadow(0, 1, false); fall != 0 || blur != 0 || spread != 0 || alpha != 0 {
		t.Fatalf("at rest there should be no shadow at all: %v %v %v %v", fall, blur, spread, alpha)
	}
	fall, blur, spread, alpha := navLiftShadow(1, 1, false)
	if fall <= 0 || blur <= fall || spread >= 0 {
		t.Fatalf("at full lift the shadow should fall soft and pooled below: %v %v %v", fall, blur, spread)
	}
	if alpha <= 0 || alpha > 0.12 {
		t.Fatalf("the shadow should be extremely faint: %v", alpha)
	}
	// Halfway up, halfway there — it rides the growth's spring.
	if _, _, _, half := navLiftShadow(0.5, 1, false); abs(half-alpha/2) > 0.001 {
		t.Fatalf("halfway up the shadow should stand halfway: %v of %v", half, alpha)
	}
	// In the dark it takes more ink to be felt, and no more.
	if _, _, _, dark := navLiftShadow(1, 1, true); dark <= alpha || dark > 0.35 {
		t.Fatalf("in the dark the shadow should be stronger, still faint: %v", dark)
	}
	// The capsule's own centre never moves for it: the shadow is
	// paint, not layout, grown or not.
	for _, hover := range []float32{0, 0.5, 1} {
		g := navCapsuleGeom(1260, 850, 1, hover)
		if abs(g.x+g.w/2-float32(laneWidth)/2) > 0.01 || abs(g.y+g.h/2-425) > 0.01 {
			t.Fatalf("hover %v: the capsule should stay centred in its lane: %v", hover, g)
		}
	}
}

// A sheet dropped on the capsule's desk opens alongside, the field
// staying in front, as on the desk that used to rest at the right edge.
func TestASheetDroppedOnTheCapsulesDeskOpensAlongside(t *testing.T) {
	state, library, tester := onField(t, 1260, 850)
	row, _ := tester.Find("Chapter")
	desk, ok := tester.Find("Desk")
	if !ok {
		t.Fatal("the desk should stand in the capsule")
	}
	dragTo(tester, row.X+row.W/2, row.Y+row.H/2, desk.X+desk.W/2, desk.Y+desk.H/2)
	if !slices.Contains(library.calls, "open alongside 7") {
		t.Fatalf("dropped on the desk, the sheet should open alongside: %v", library.calls)
	}
	if state.OnDesk() {
		t.Fatal("the field should stay in front")
	}
}

// The fill is one circle sliding between the places, as the view
// switch's thumb slides: it stands whole behind the place shown,
// fades where it last stood where none is shown, and keeps that
// stand at the desk, so coming back it is already home.
func TestTheCapsulesFillSlidesBetweenPlaces(t *testing.T) {
	// The slide is one shared, damped pace for both capsules' fills
	// (thumbSlide, motion.go): slower than a hover tint's quick
	// answer, well short of the scene's flight.
	if thumbSlide <= components.MotionQuick || thumbSlide >= components.MotionScene {
		t.Fatalf("the fill should slide slower than quick, short of the scene: %v", thumbSlide)
	}
	g := navCapsuleGeom(1260, 850, 1, 0)
	for _, place := range []navPlace{navHome, navDesk, navTrash, navSettings} {
		at := g.top(place) / g.unit
		if on := navFillOn(at, 1, g, place); on != 1 {
			t.Fatalf("settled on %v, the fill should stand whole behind it: %v", place, on)
		}
	}
	// Halfway from Home to the desk, it stands half behind each.
	mid := (g.top(navHome) + g.top(navDesk)) / 2 / g.unit
	if on := navFillOn(mid, 1, g, navHome); on < 0.4 || on > 0.6 {
		t.Fatalf("passing between places, the fill should stand half behind Home: %v", on)
	}
	// Shown nowhere, it stands behind nothing, wherever it rests.
	if on := navFillOn(g.top(navHome)/g.unit, 0, g, navHome); on != 0 {
		t.Fatalf("faded out, the fill should stand behind nothing: %v", on)
	}
	state, _, tester := onField(t, 1260, 850)
	if state.field.navThumb != navHome {
		t.Fatal("at the root, the fill should stand at Home")
	}
	if err := tester.Click("Show Trash"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if state.field.navThumb != navTrash {
		t.Fatal("in the trash, the fill should have slid to the trash")
	}
	// A search shows no place; the fill keeps its stand, fading there.
	state.SetFieldQuery("chapter")
	settle(tester)
	if state.navPlace() != navNone || state.field.navThumb != navTrash {
		t.Fatal("in a search, the fill should keep its last stand")
	}
	state.SetFieldQuery("")
	settle(tester)
	if state.field.navThumb != navHome {
		t.Fatal("back at the root, the fill should have slid home")
	}
	// At the desk and back, it never leaves Home's stand.
	if err := tester.Click("Chapter"); err != nil {
		t.Fatal(err)
	}
	settle(tester)
	if !state.OnDesk() || state.field.navThumb != navHome {
		t.Fatal("at the desk, the fill should keep Home's stand")
	}
	state.returnToField()
	settle(tester)
	if state.field.navThumb != navHome {
		t.Fatal("coming back, the fill should already stand home")
	}
}

// The capsule's places are places, not toggles: pressing the place
// the window is already in stays there, the fill standing where it
// stands — Home, the trash and the settings alike. The verbs keep
// their toggle, and the desk, pressed with a sheet open, comes up
// and takes the capsule away with the field, making nothing new.
func TestPressingThePlaceYouAreInStaysThere(t *testing.T) {
	state, library, tester := onField(t, 1260, 850)
	press := func(label string) {
		t.Helper()
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
		settle(tester)
	}
	press("Home")
	press("Home")
	if state.navPlace() != navHome || state.field.navThumb != navHome {
		t.Fatal("Home pressed again should stay home")
	}
	press("Show Trash")
	press("Show Trash")
	if !state.inTrash() || state.navPlace() != navTrash || state.field.navThumb != navTrash {
		t.Fatal("the trash pressed again should stay in the trash, the fill with it")
	}
	press("Show settings")
	press("Show settings")
	if !state.InSettings() || state.navPlace() != navSettings || state.field.navThumb != navSettings {
		t.Fatal("the settings pressed again should stay in the settings, the fill with it")
	}
	// The verbs still toggle: the keyboard's way in is also its way out.
	press("Home")
	state.DoVerb(VerbShowTrash)
	settle(tester)
	if !state.inTrash() {
		t.Fatal("the trash verb should show the trash")
	}
	state.DoVerb(VerbShowTrash)
	settle(tester)
	if state.inTrash() {
		t.Fatal("the trash verb again should leave the trash")
	}
	state.ShowSettings()
	settle(tester)
	if !state.InSettings() {
		t.Fatal("the settings verb should show the settings")
	}
	state.ShowSettings()
	settle(tester)
	if state.InSettings() {
		t.Fatal("the settings verb again should leave the settings")
	}
	// The desk: up it comes, the capsule away, no sheet made.
	press("Desk")
	if !state.OnDesk() {
		t.Fatal("the desk pressed should bring the desk up")
	}
	if r, ok := tester.Find("Desk"); ok && r.X < 60 {
		t.Fatal("at the desk the capsule should be away, so it cannot be pressed again")
	}
	if slices.ContainsFunc(library.calls, func(c string) bool {
		return strings.HasPrefix(c, "new sheet ")
	}) {
		t.Fatalf("the desk pressed with a sheet open should make nothing: %v", library.calls)
	}
}
