package shell

import (
	"strings"

	"github.com/caelyreth/incipit/internal/ui/components"
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/caelyreth/incipit/locales"
	"github.com/egoist/mygo/ui"
)

// The window's places stand together in one quiet capsule at the left
// edge, centred down the window: Home, the desk, then past a divider
// the trash and the settings. It stands over the field — home, trash
// and settings alike — and goes away with the field as the desk comes
// up, under the same veil the view switch fades under (View), so
// writing is left alone with the sheet; Escape, the sheet's close and
// the verbs still bring the field, and it, back. It never expands
// into labels; the pointer on it, it only grows a little in place
// (navHoverGrow), about its own centre, and settles back as the
// pointer leaves. Where motion is off, it does not grow at all.
//
// One place at a time stands filled, the place the window is in. In a
// group, a search or the commands none of them is: Home is the
// library's root alone, not wherever the field happens to be.

// navPlace is where the window stands, for the capsule's one filled
// item; navNone where it stands in none of the capsule's places.
type navPlace uint8

const (
	navNone navPlace = iota
	navHome
	navDesk
	navTrash
	navSettings
)

// navPlace reports the capsule place the window is in. The desk comes
// first: the field under it may show the trash or the settings, but
// the window is at the desk. Home is the library root — no group, no
// words; a view condition alone ($sort, $bands) is still the root,
// only shown another way.
func (s *State) navPlace() navPlace {
	switch {
	case s.OnDesk():
		return navDesk
	case s.InSettings():
		return navSettings
	case s.inTrash():
		return navTrash
	case s.mode() != modeLibrary || strings.TrimSpace(s.field.words) != "":
		return navNone
	}
	for _, text := range s.field.conditions {
		switch conditionKey(text) {
		case "sort", "bands":
		default:
			return navNone
		}
	}
	return navHome
}

// The capsule's measures at the reference type size: an item as wide
// as the lane's round buttons always were, the padding and gap the
// view switch's capsule keeps in its own proportions, and the
// divider's room, its line standing in the middle of it. The padding
// is counted inside the capsule's rim (components.Rim), which takes
// its own point from what the capsule holds, so the filled place
// stands the rim and the padding — four points — from either edge
// alike, never a point nearer one side than the other.
const (
	navItem    = settingsSize
	navPad     = 3
	navGap     = 4
	navDivider = 9
	// navHoverGrow is how much the capsule grows under the pointer:
	// the shared hover lift's growth (components.HoverGrow), the
	// writing toolbar's alike, so the two never drift apart.
	navHoverGrow = components.HoverGrow
)

// navLiftShadow is the capsule's hover shadow: the shared hover
// lift's (components.LiftShadow), counted from the same animated
// hover the growth is.
func navLiftShadow(hover, k float32, dark bool) (fall, blur, spread, alpha float32) {
	return components.LiftShadow(hover, k, dark)
}

// navGeom is where the capsule and its items stand, in the window for
// the capsule itself and within it for the items.
type navGeom struct {
	x, y, w, h      float32
	unit            float32
	item, pad, gap  float32
	home, desk      float32
	divider         float32
	trash, settings float32
}

// navCapsuleGeom is the capsule's stand in a window w by h, at the
// type's scale k, grown hover of the way to navHoverGrow. It stands
// centred in the field lane the field already leaves at the left
// (laneRoom), so at rest its left inset is the corner padding the
// view switch keeps at the right (chromeInset), and grown it still
// ends before the field begins; down the window it stands centred,
// and growing moves neither centre.
func navCapsuleGeom(w, h, k, hover float32) navGeom {
	u := k * (1 + navHoverGrow*hover)
	g := navGeom{unit: u, item: navItem * u, pad: navPad * u, gap: navGap * u}
	g.w = components.Around(g.item, g.pad)
	g.h = 2*components.Rim + 2*g.pad + 4*g.item + 4*g.gap + navDivider*u
	g.x = laneWidth*k/2 - g.w/2
	g.y = h/2 - g.h/2
	g.home = g.pad
	g.desk = g.home + g.item + g.gap
	g.divider = g.desk + g.item + g.gap
	g.trash = g.divider + navDivider*u + g.gap
	g.settings = g.trash + g.item + g.gap
	return g
}

// top is where place stands down the capsule, within it.
func (g navGeom) top(place navPlace) float32 {
	switch place {
	case navDesk:
		return g.desk
	case navTrash:
		return g.trash
	case navSettings:
		return g.settings
	}
	return g.home
}

// navCapsuleView draws the capsule over the field, in the view
// switch's own language: the page's ground, a hairline rim, the place
// shown filled inverse (laneCircleButton). It is built under the
// desk's veil (View), so it fades with the field as the desk comes
// up and back in as the field returns; once the desk has come up
// over the field (hidden, as the view switch goes) it is not built
// at all, and while the desk is up or coming up it takes no press,
// so a press meant for the sheet never lands on a place beneath it.
func (s *State) navCapsuleView(c *ui.Context, semantic theme.Theme, w, h float32, hidden, animate bool) {
	if hidden {
		return
	}
	k := s.Settings.UIFontSize / theme.DefaultUIFontSize
	box := ui.Box(c).Key("nav-capsule").Absolute().IgnoreInput(s.OnDesk()).
		Role(ui.RoleGroup).Label(locales.FieldLane())
	// The pointer on it, it grows a little in place; the growth is
	// laid out about its centre (navCapsuleGeom), so nothing else
	// moves and the items under the pointer stay under it. It grows
	// as a sheet opens — the scene's own spring (MotionScene, as
	// viewAt goes), settling with a small overshoot — not at a
	// hover tint's quick pace, which read as a snap, not a breath.
	hover := components.LiftHover(box, animate)
	g := navCapsuleGeom(w, h, k, hover)
	box.Left(g.x).Top(g.y).Size(g.w, g.h).Radius(g.w / 2).
		Border(components.Rim, semantic.Border.Variant).Background(semantic.Surface.Page)
	// Growing, it lifts: a shadow too faint to name pools under it,
	// counted from the same hover on the same spring, so it rises
	// as the capsule grows and recedes as it settles back. At rest
	// there is none at all — the page is flat, and only the lift
	// is felt. Where motion is off hover never leaves nothing, so
	// no shadow stands there either. The ink is a deep cool grey,
	// the palette's own dark, never a warm smudge.
	components.ApplyLiftShadow(box, hover, k, semantic.Dark)
	place := s.navPlace()
	// The fill is one circle standing behind the place shown, sliding
	// to the next as the window goes there, as the view switch's does
	// (list.go): the same follow at the same pace, the glyphs turning
	// inverse as it stands behind them. It is counted at the reference
	// size, so the hover growth carries it with the capsule and it
	// stands centred, the rim and the padding from either edge alike,
	// grown or not, sliding or settled. Where no place is shown — a
	// group, a search, the commands — it fades where it last stood;
	// at the desk it keeps that stand under the veil, so coming back
	// it is already home, not sliding in from the desk. Its first
	// stand is where the window already is: it comes from nowhere.
	if place == navHome || place == navTrash || place == navSettings {
		s.field.navThumb = place
	}
	stand := s.field.navThumb
	if stand == navNone {
		stand = navHome
	}
	at := g.top(stand) / g.unit
	shown := map[bool]float32{true: 1}[place == navHome || place == navTrash || place == navSettings]
	if animate {
		at = components.Follow(box, "thumb", at, thumbSlide)
		shown = components.Follow(box, "thumb-shown", shown, thumbSlide)
	}
	// How far the fill stands behind a place, for its glyph.
	on := func(p navPlace) float32 { return navFillOn(at, shown, g, p) }
	box.Children(func() {
		// The divider: a short quiet line between where sheets are
		// kept and read, and where they are put away. The fill passes
		// over it on its way, as a thumb over a line.
		ui.Box(c).Key("nav-divider").Absolute().
			Left(g.pad + 6*g.unit).Top(g.divider + (navDivider*g.unit-1)/2).
			Size(g.item-12*g.unit, 1).Radius(0.5).
			Background(semantic.Border.Variant).IgnoreInput(true).ZIndex(-1)
		ui.Box(c).Key("nav-thumb").Absolute().Left(g.pad).Top(at * g.unit).
			Size(g.item, g.item).Radius(g.item / 2).
			Background(semantic.Surface.Inverse).Opacity(shown).
			IgnoreInput(true)
		s.homeButton(c, semantic, g.item, on(navHome), animate, place == navHome).
			Absolute().Left(g.pad).Top(g.home)
		s.deskButton(c, semantic, g, k, on(navDesk), animate, place == navDesk)
		s.trashButton(c, semantic, g.pad, g.trash, g.item, k, on(navTrash), animate, place == navTrash)
		s.settingsButton(c, semantic, g.item, on(navSettings), animate, place == navSettings).
			Absolute().Left(g.pad).Top(g.settings)
	})
}

// navFillOn is how far the capsule's sliding fill, standing at at
// (counted at the reference size) and shown, stands behind place:
// whole where it rests on it, fading over the item and gap either
// side as it passes, as the view switch's choices count it.
func navFillOn(at, shown float32, g navGeom, place navPlace) float32 {
	return shown * max(0, 1-abs32(at-g.top(place)/g.unit)/(navItem+navGap))
}

// deskButton is the capsule's desk: filled while the window is there.
// No count stands on it — the field's own open marks already say
// which sheets are on the desk, and saying it twice is noise. Pressed
// with sheets open, the desk comes up; pressed with none, a new sheet
// is made on it and
// the desk comes up on that, as pressing the empty desk that used
// to rest at the window's edge always did (leanDesk) — the place is
// never a dead grey. What is dropped on it opens alongside, as on
// that resting desk, the field staying in front.
func (s *State) deskButton(c *ui.Context, semantic theme.Theme, g navGeom, k, on float32, animate, selected bool) {
	open := len(s.Open)
	t := takes{sheets: true}
	reach := dropReach * k
	zone, near, fromNear, droppedNear := s.reachFor(c, "desk-reach", t)
	zone.Left(g.pad - reach).Top(g.desk-reach).Size(g.item+2*reach, g.item+2*reach)
	hint := locales.GoToDesk()
	if open == 0 {
		hint = locales.NewSheetOnDesk()
	}
	btn := laneCircleButton(c, semantic, "desk", components.IconDesk,
		locales.Desk(), hint, "", selected, on, g.item, animate)
	btn.Absolute().Left(g.pad).Top(g.desk)
	if s.groupClicked(btn) {
		if open == 0 && s.Library != nil {
			s.Library.NewSheet(s.CurrentGroup(), Last)
		}
		s.ShowDesk()
	}
	if open > 0 {
		btn.ContextMenu(s.openSheetsMenu)
	}
	over, dropped, ok := dragOn(btn, t)
	s.dropHighlight(c, semantic, btn, s.field.drag != nil && t.of(s.field.drag), over || near, animate)
	switch {
	case ok:
		s.deskDropped(dropped)
	case droppedNear:
		s.deskDropped(fromNear)
	}
}

// deskDropped opens what was dropped on the capsule's desk alongside
// the sheets already there, the field staying in front.
func (s *State) deskDropped(d shellDrag) {
	if s.Library == nil {
		return
	}
	// Opening alongside leaves the field in front: keepDesk must
	// not read the new front column as a sheet just opened.
	s.desk.alongside = 2
	for _, id := range s.carried(d) {
		s.Library.OpenSheet(id, true)
	}
	s.delivered(d)
}
