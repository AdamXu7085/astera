package shell

import (
	"fmt"
	"slices"

	"github.com/caelyreth/incipit/internal/ui/components"
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/caelyreth/incipit/locales"
	"github.com/egoist/mygo/ui"
)

// The tray is a box at the desk lane's foot, under the desk and as wide
// (field-and-desk.md §4.6): sheets are set aside in it for a while. A
// sheet dragged to it from the field leaves the field for the tray, though
// it stays filed where it is. It goes out only where it is taken: dragged
// onto a group, a group's row, or the field in a group, it is filed there;
// onto the desk it opens; let go anywhere else, it stays in the tray. The tray dragged out
// whole does so with them all. Its menu is the menu for picked sheets, and
// a sheet's menu puts it back. It holds them only for now: emptied, or
// with the app closed, each is back where it was. It is a shelf
// (shelf.go), sunk and of a fixed size, filling the lane under the desk,
// its sheets drawn as the field draws them, smaller.

// trayDrag is the tray dragged out whole.
type trayDrag struct{}

func (trayDrag) shellDrag() {}

// inTray reports whether the tray holds the sheet id.
func (s *State) inTray(id string) bool {
	return slices.ContainsFunc(s.lane.held, func(sh SheetItem) bool { return sh.ID == id })
}

// trayIDs are the sheets the tray holds.
func (s *State) trayIDs() []string {
	ids := make([]string, len(s.lane.held))
	for i, sh := range s.lane.held {
		ids[i] = sh.ID
	}
	return ids
}

// toTray sets the sheets ids aside in the tray, after those it holds, as
// the field shows them.
func (s *State) toTray(ids []string) {
	for _, id := range ids {
		if sh, ok := s.shownSheet(id); ok && !s.inTray(id) {
			s.lane.held = append(slices.Clip(s.lane.held), sh)
		}
	}
	s.lane.heldRev++
}

// outOfTray puts the sheets ids back where they were.
func (s *State) outOfTray(ids []string) {
	// A new list, as a frame may still be drawing the old.
	var kept []SheetItem
	for _, sh := range s.lane.held {
		if !slices.Contains(ids, sh.ID) {
			kept = append(kept, sh)
		}
	}
	s.lane.held = kept
	s.lane.heldRev++
	s.keepTrayPicked()
}

// shownSheet is the sheet id as the field shows it.
func (s *State) shownSheet(id string) (SheetItem, bool) {
	for _, cd := range s.field.found.cards {
		if b, ok := cd.kind.(block); ok {
			for _, e := range b.entries {
				if e.sheet.ID == id {
					return e.sheet, true
				}
			}
		}
	}
	return SheetItem{}, false
}

// carried is the sheets d carries: the sheet dragged, with the others
// selected with it, or all the tray holds.
func (s *State) carried(d shellDrag) []string {
	switch d := d.(type) {
	case sheetDrag:
		// A sheet selected with others goes with them, as a Mac's files
		// do, on the field and in the tray alike.
		if d.tray {
			if picked := s.trayPickedIDs(); len(picked) > 1 && slices.Contains(picked, d.id) {
				return picked
			}
		} else if s.isPicked("sheet:"+d.id) {
			if picked := s.pickedOf("sheet:"); len(picked) > 1 {
				return picked
			}
		}
		return []string{d.id}
	case trayDrag:
		return s.trayIDs()
	}
	return nil
}

// dragRow is the field row d was dragged from, where it was one: a
// sheet out of the tray, or a group. The tray whole is no row.
func dragRow(d shellDrag) (string, bool) {
	switch d := d.(type) {
	case sheetDrag:
		if !d.tray {
			return "sheet:" + d.id, true
		}
	case groupDrag:
		return "group:" + d.id, true
	}
	return "", false
}

// trashDropped puts what was dropped on the trash in it: the sheets d
// carries, out of the tray if they came from it, or a group. A row
// dragged out of a selection takes the selection with it, as its menu
// does — the whole of it goes, sheets and groups alike, in one change.
// A row dragged from outside the selection goes alone, and the
// selection stands, as a menu on an unselected row leaves it.
func (s *State) trashDropped(d shellDrag) {
	if id, ok := dragRow(d); ok && s.isPicked(id) && len(s.field.picked) > 1 {
		s.trashPicked()
		return
	}
	switch d := d.(type) {
	case sheetDrag, trayDrag:
		s.trashSheets(s.carried(d))
		if id, ok := dragRow(d); ok {
			s.unpick(id)
		}
		s.delivered(d)
	case groupDrag:
		if g, ok := s.Library.Group(d.id); ok && !g.Inbox && s.trashGroup(g) {
			s.unpick("group:" + d.id)
		}
	}
}

// delivered lets the tray go of what d took out of it, once a drop has
// taken it.
func (s *State) delivered(d shellDrag) {
	switch d := d.(type) {
	case sheetDrag:
		if d.tray {
			s.outOfTray(s.carried(d))
		}
	case trayDrag:
		s.outOfTray(s.trayIDs())
	}
}

// The tray's own selection, apart from the field's: its sheets are
// not in the field's order, and it stands while the field is
// navigated to where they will be filed. Cmd-click adds a sheet or
// lets it go, Shift-click takes the run from the anchor, a plain
// click lets the selection go and opens, as on the field (picks.go).
// While it stands the tray stays open (trayDockView); Escape and a
// press on the field's blank ground let it go.

func (s *State) trayIsPicked(id string) bool { return slices.Contains(s.lane.trayPicked, id) }

// trayPickedIDs is the selection in the tray's order.
func (s *State) trayPickedIDs() []string {
	var out []string
	for _, sh := range s.lane.held {
		if s.trayIsPicked(sh.ID) {
			out = append(out, sh.ID)
		}
	}
	return out
}

// keepTrayPicked lets go of selected sheets the tray no longer holds.
func (s *State) keepTrayPicked() {
	s.lane.trayPicked = s.trayPickedIDs()
	if len(s.lane.trayPicked) == 0 {
		s.lane.trayAnchor = ""
	}
}

// trayPickRow does what a click on a tray row does with mods,
// reporting whether it selected rather than went on.
func (s *State) trayPickRow(id string, mods ui.Modifiers) bool {
	switch {
	case mods&ui.Cmd != 0:
		if i := slices.Index(s.lane.trayPicked, id); i >= 0 {
			s.lane.trayPicked = slices.Delete(slices.Clone(s.lane.trayPicked), i, i+1)
		} else {
			s.lane.trayPicked = append(slices.Clone(s.lane.trayPicked), id)
		}
		s.lane.trayAnchor = id
	case mods&ui.Shift != 0:
		ids := s.trayIDs()
		from, to := slices.Index(ids, s.lane.trayAnchor), slices.Index(ids, id)
		if to < 0 {
			return true
		}
		if from < 0 {
			from = to
		}
		s.lane.trayPicked = slices.Clone(ids[min(from, to) : max(from, to)+1])
	default:
		s.lane.trayPicked, s.lane.trayAnchor = nil, id
		return false
	}
	return true
}

// trayView draws the tray in the desk lane, under where the desk rests and
// as wide, in the window h tall.
func (s *State) trayView(c *ui.Context, semantic theme.Theme, h, k float32, hidden, animate bool) {
	if s.Library == nil {
		return
	}
	held, ids := s.lane.held, s.trayIDs()
	desk := s.lane.preview
	top := desk.Y + desk.H + 48*k
	sh := shelf{
		key: "tray", name: locales.Tray(), icon: components.IconTray, label: locales.SheetsInTray(), count: len(held), right: true,
		width: desk.W, top: top, most: h - top - 24*k, fixed: true, inset: true, takes: takes{sheets: true},
	}
	if len(held) > 0 {
		sh.drag = trayDrag{}
		sh.menu = func(m *ui.Menu) {
			s.sheetsMenu(ids, func() { s.outOfTray(ids) })(m)
			m.Separator()
			if components.MenuItem(m.Item(locales.EmptyTray()), components.IconTray).Chosen() {
				s.outOfTray(ids)
			}
		}
	}
	// Its sheets stand two abreast where it is wide enough for them.
	inner := desk.W - 2*10*k - 12*k
	cols := max(1, min(2, int((inner+8*k)/(180*k+8*k))))
	dropped, ok := s.shelfView(c, semantic, sh, &s.lane.tray, k, hidden, animate, func(out float32) {
		for at := 0; at < len(held); at += cols {
			ui.Row(c).Key(fmt.Sprint("row-", at)).WidthPercent(100).Gap(8 * k).AlignItems(ui.Stretch).Children(func() {
				for _, sheet := range held[at:min(at+cols, len(held))] {
					s.trayCard(c, semantic, sheet, (inner-float32(cols-1)*8*k)/float32(cols), out, k, animate)
				}
			})
		}
	}, func(out float32) {
		if len(held) == 0 {
			ui.Column(c).Key("empty").Grow(1).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				shelfHint(c, semantic, locales.TrayHint(), true, 0, out, k, animate)
			})
		}
	})
	// A sheet comes in with the others picked with it.
	if d, isSheet := dropped.(sheetDrag); ok && isSheet && !d.tray {
		in := s.carried(d)
		s.field.picked = nil
		s.toTray(in)
	}
}

// trayCard is a sheet in the tray, as the field shows a sheet, width wide:
// pressed it opens on the desk, with Option alongside the sheets open;
// dragged out it goes alone; its menu is the sheet's, and puts it back.
// Its words show as much as shown says.
func (s *State) trayCard(c *ui.Context, semantic theme.Theme, sh SheetItem, width, shown, k float32, animate bool) {
	btn := ui.ButtonBase(c.Key("tray-"+sh.ID)).Width(width).Shrink(0).Padding(10*k, 12*k, 10*k, 12*k).Gap(4 * k).
		AlignItems(ui.Start).Radius(theme.DefaultControls.Radius * k).FocusRing(false).KeepFocus().Label(sheetTitle(sh))
	hover := components.HoverAmount(btn, btn.Hovered(), animate)
	btn.Background(components.Blend(semantic.Surface.Page, semantic.GhostElement.Hover, hover)).
		Border(1, components.Blend(semantic.Border.Variant, semantic.Border.Default, hover))
	// Dragged, it shows its words, though the tray goes back under it.
	if s.dragFrom(btn, sheetDrag{id: sh.ID, tray: true}) {
		shown = 1
	}
	btn.ContextMenu(func(m *ui.Menu) {
		s.sheetMenu(sh.ID, sh.Pinned, false)(m)
		m.Separator()
		if components.MenuItem(m.Item(locales.PutBack()), components.IconUndo).Chosen() {
			s.outOfTray([]string{sh.ID})
		}
	})
	if btn.Clicked() {
		s.Library.OpenSheet(sh.ID, btn.ClickModifiers()&ui.Alt != 0)
		s.ShowDesk()
	}
	btn.Children(func() {
		ui.Column(c).Key("card").WidthPercent(100).Gap(4 * k).Opacity(shown).Children(func() {
			components.Label(c, sheetTitle(sh), theme.TextSmall, semantic.Text.Default).SingleLine()
			if sh.Excerpt != "" {
				components.Label(c, sh.Excerpt, theme.TextXSmall, semantic.Text.Muted).MaxLines(2)
			}
			if sh.Words > 0 {
				components.Label(c, locales.WordsCount(sh.Words, thousands(sh.Words)), theme.TextXSmall, semantic.Text.Muted).SingleLine().FontFeatures("tnum")
			}
		})
	})
}

// sheetsMenu is what a menu does to the sheets ids at once, done after it
// did it.
func (s *State) sheetsMenu(ids []string, done func()) func(*ui.Menu) {
	return func(m *ui.Menu) {
		n := len(ids)
		if components.MenuItem(m.Item(locales.OpenSheets(n)), components.IconFileText).Chosen() {
			for _, sh := range ids {
				s.Library.OpenSheet(sh, true)
			}
			done()
			s.ShowDesk()
		}
		m.Separator()
		s.moveMenu(m, func(group string) {
			s.moveSheets(ids, group)
			done()
		}, "")
		m.Separator()
		if components.MenuItemLabel(m.Item(locales.MoveSheetsToTrash(n)), locales.MoveSheetsToTrash(n), components.IconTrash).Danger().Chosen() {
			s.trashSheets(ids)
			done()
		}
	}
}

// The tray's new stand (2026-12-14): no longer a shelf resting in the
// lane, it lives only while sheets are being carried. Dragging a sheet
// raises it at the window's bottom-right corner — clear of the search
// pill at the centre in either view, the nav capsule at the left and
// the contents rail down the right — as an open shelf to drop into.
// Holding sheets, it shrinks into a small capsule (icon and count)
// that stays there across places, field and list alike; the pointer
// on it, it grows back into the list to drag sheets out of, each
// filed where it is dropped and gone from the tray. Emptied, it sinks
// away. Under the desk's veil it goes with the field, as the nav
// capsule does, its sheets kept for the return.
//
// One spring carries the whole morph: shown and open both ride
// Settle(MotionScene), the scene's own spring the nav lift and a
// sheet opening use, and the box's size, radius and stand are counted
// from the one animated open, so capsule and shelf are the same thing
// at two sizes, never one swapped for the other. The capsule's radius
// is half its height; the shelf's is the panel radius the cards keep;
// between, it is counted between. The hover lift is the shared one
// (components.LiftHoverHeld): growth while it stands as a capsule,
// the faint shadow while the pointer is on it either way. Where
// motion is off, shown and open jump and no lift stands.

// trayGeom is where the tray stands and how big, counted from how far
// open it is: 0 the capsule, 1 the shelf.
type trayGeom struct{ x, y, w, h, radius float32 }

func trayGeometry(w, h, k, open float32, held int) trayGeom {
	margin := 20 * k
	capsuleW, capsuleH := 84*k, 40*k
	shelfW := min(330*k, max(capsuleW, w-2*margin))
	rows := min(max(held, 1), 5)
	shelfH := 38*k + 10*k + float32(rows)*38*k + float32(rows-1)*6*k + 10*k
	if held == 0 {
		shelfH = 96 * k
	}
	shelfH = min(shelfH, max(capsuleH, h-2*margin))
	g := trayGeom{
		w: capsuleW + (shelfW-capsuleW)*open,
		h: capsuleH + (shelfH-capsuleH)*open,
	}
	g.radius = capsuleH/2 + (theme.DefaultControls.PanelRadius*k-capsuleH/2)*min(max(open, 0), 1)
	g.x = w - margin - g.w
	g.y = h - margin - g.h
	return g
}

// trayDockView draws the tray at the window's bottom-right, w by h,
// under the desk's veil (View): hidden, as the field is under the
// desk, it is not built at all.
func (s *State) trayDockView(c *ui.Context, semantic theme.Theme, w, h float32, hidden, animate bool) {
	if hidden || s.Library == nil {
		return
	}
	k := s.Settings.UIFontSize / theme.DefaultUIFontSize
	held, ids := s.lane.held, s.trayIDs()
	drag, draggingSheet := s.field.drag.(sheetDrag)
	carrying := draggingSheet && !drag.tray
	fromTray := draggingSheet && drag.tray || func() bool { _, ok := s.field.drag.(trayDrag); return ok }()
	away := s.InSettings() || s.commanding()
	shownTo := float32(0)
	if !away && (len(held) > 0 || carrying) {
		shownTo = 1
	}
	box := ui.Box(c).Key("tray-dock").Absolute().Clip().Role(ui.RoleGroup)
	if shownTo > 0 {
		box.Label(locales.SheetsInTray())
	}
	// The pointer on it opens it, after the create area's grace on
	// leaving, so crossing its edge does not make it flicker; a press
	// pins it open for hands that would rather click than hover.
	_, _, over := box.PointerPosition()
	if over {
		s.lane.trayHoverAt = c.Now()
	}
	hovering := over || (!s.lane.trayHoverAt.IsZero() && c.Now().Sub(s.lane.trayHoverAt) < createFoldGrace)
	if hovering && !over {
		c.After(createFoldGrace - c.Now().Sub(s.lane.trayHoverAt))
	}
	if box.Clicked() && box.ClickModifiers()&(ui.Cmd|ui.Shift) == 0 && shownTo > 0 && len(held) > 0 && !carrying {
		s.lane.trayPinned = !s.lane.trayPinned
	}
	openTo := float32(0)
	if !away && (carrying || (len(held) > 0 && (hovering || s.lane.trayPinned || len(s.lane.trayPicked) > 0) && !fromTray)) {
		openTo = 1
	}
	if len(held) == 0 {
		s.lane.trayPinned = false
	}
	shown, open := shownTo, openTo
	if animate {
		shown = box.AnimateTo("tray-shown", shownTo, components.Settle(components.MotionScene))
		open = box.AnimateTo("tray-open", openTo, components.Settle(components.MotionScene))
	} else {
		box.Jump("tray-shown", shownTo)
		box.Jump("tray-open", openTo)
	}
	g := trayGeometry(w, h, k, open, len(held))
	// Rising, it comes up from below its stand and fades in on the
	// same spring; sinking, it goes back the same way.
	rise := (1 - min(max(shown, 0), 1)) * 24 * k
	lift := components.LiftHoverHeld(box, animate, openTo > 0 && over)
	overDrop, dropped, droppedOK := dragOn(box, takes{sheets: true})
	// The capsule is a small target: a drag let go just short of
	// it still reaches it, as at the desk and the trash.
	zone, near, fromNear, droppedNear := s.reachFor(c, "tray-reach", takes{sheets: true})
	if zone.Valid() {
		reach := dropReach * k
		zone.Left(g.x - reach).Top(g.y - reach).Size(g.w+2*reach, g.h+2*reach)
	}
	if droppedNear && !droppedOK {
		dropped, droppedOK = fromNear, true
	}
	lit := map[bool]float32{true: 1}[overDrop || near]
	if animate {
		lit = components.Follow(box, "tray-lit", lit, components.MotionQuick)
	}
	ground := components.Blend(semantic.Surface.Page, semantic.Accent.Tint, lit)
	rim := components.Blend(semantic.Border.Variant, semantic.Accent.Foreground, lit)
	box.Left(g.x).Top(g.y).Size(g.w, g.h).Radius(g.radius).
		Border(components.Rim, rim).Background(ground).
		Opacity(min(max(shown, 0), 1)).Translate(0, rise).
		IgnoreInput(shownTo == 0 && shown < 0.5).AccessHidden(shownTo == 0)
	if grow := 1 + components.HoverGrow*lift*(1-min(max(open, 0), 1)); grow > 1.001 {
		box.Scale(grow, grow)
	}
	components.ApplyLiftShadow(box, lift*min(max(shown, 0), 1), k, semantic.Dark)
	if len(held) > 0 {
		box.ContextMenu(func(m *ui.Menu) {
			s.sheetsMenu(ids, func() { s.outOfTray(ids) })(m)
			m.Separator()
			if components.MenuItem(m.Item(locales.EmptyTray()), components.IconTray).Chosen() {
				s.outOfTray(ids)
			}
		})
	}
	openShown := min(max(open, 0), 1)
	box.Children(func() {
		// The capsule: the tray's icon and how many it holds, fading
		// as the shelf grows out of it. An empty tray summoned by a
		// drag has no capsule to grow from, so none is built: its
		// icon would only ghost in the middle beside the shelf's
		// own header. Holding sheets, the capsule lets go in the
		// first half of the opening, before the header has fully
		// arrived, so the icon is never in two places at once.
		if len(held) > 0 {
			capsule := ui.Row(c).Key("tray-capsule").Absolute().Left(0).Top(0).Size(g.w, g.h).
				AlignItems(ui.Center).Justify(ui.Center).Gap(7 * k).
				Opacity(trayCapsuleOpacity(len(held), openShown)).IgnoreInput(true)
			capsule.Children(func() {
				ui.Icon(c, components.IconTray.SVG()).FontSize(17 * k).TextColor(semantic.Icon.Muted).Shrink(0)
				s.trayCount(c, semantic, len(held), k)
			})
		}
		// The shelf: its name and count over the sheets it holds, or
		// its hint while a drag is looking for somewhere to set a
		// sheet aside. It stands at the shelf's own size inside the
		// morphing box, clipped by it, fading in as the room for it
		// opens — appearing, not uncovered.
		shelfG := trayGeometry(w, h, k, 1, len(held))
		shelf := ui.Column(c).Key("tray-shelf").Absolute().
			Left(g.w - shelfG.w).Top(g.h - shelfG.h).Size(shelfG.w, shelfG.h).
			Padding(10 * k).Gap(6 * k).Opacity(openShown).
			IgnoreInput(open < 0.5 && !fromTray)
		shelf.Children(func() {
			// The header's room; the header itself stands on the
			// morphing box below, so it is there from the first
			// frame of the opening, fading in, rather than being
			// uncovered at full strength when the clip reaches
			// the shelf's top-left corner last.
			ui.Box(c).Key("tray-head-room").Height(28 * k).Shrink(0)
			if len(held) == 0 {
				ui.Column(c).Key("tray-empty").Grow(1).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
					components.Label(c, locales.TrayHint(), theme.TextXSmall, semantic.Text.Muted).
						MaxLines(3).TextAlign(ui.Center).PaddingX(12 * k)
				})
				return
			}
			ui.Scroll(c).Key("tray-held").Grow(1).MinHeight(0).Scrollbars(false).
				TrackScroll(&s.lane.trayScroll).Children(func() {
				ui.Column(c).Key("tray-list").WidthPercent(100).Gap(6 * k).Children(func() {
					for _, sheet := range held {
						s.trayRow(c, semantic, sheet, k, animate)
					}
				})
			})
		})
		// The header, on the box's own top-left: its icon and name
		// fade in on the same open progress as the empty tray's
		// hint inside the shelf, and finish with it.
		head := ui.Row(c).Key("tray-head").Absolute().Left(14 * k).Top(10 * k).Right(14 * k).Height(28 * k).
			AlignItems(ui.Center).Gap(7 * k).Opacity(trayFade(openShown)).IgnoreInput(true)
		head.Children(func() {
			ui.Icon(c, components.IconTray.SVG()).FontSize(15 * k).TextColor(semantic.Icon.Muted).Shrink(0)
			components.Label(c, locales.Tray(), theme.TextSmall, semantic.Text.Heading).Grow(1).MinWidth(0).SingleLine()
			if len(held) > 0 {
				s.trayCount(c, semantic, len(held), k)
			}
		})
	})
	// A sheet comes in with the others picked with it. One dragged
	// out of the tray and let go back on it stays, as it was.
	if d, isSheet := dropped.(sheetDrag); droppedOK && isSheet && !d.tray {
		in := s.carried(d)
		s.field.picked = nil
		s.toTray(in)
		s.field.spring = springing{}
		s.field.dropClickBlocked = true
	}
}

// trayFade is how far the shelf's words have arrived, from how far
// open it is: the header and the hint ride it together.
func trayFade(open float32) float32 { return min(max(open, 0), 1) }

// trayCapsuleOpacity is how much of the capsule shows: nothing while
// the tray is empty, and gone by the opening's halfway while it
// holds sheets, so its icon never stands beside the header's.
func trayCapsuleOpacity(held int, open float32) float32 {
	if held <= 0 {
		return 0
	}
	return min(max(1-2*open, 0), 1)
}

// trayCount is how many sheets the tray holds, counted in the accent
// as a drag's count is. An empty tray counts nothing: no badge at
// all, not even for the frames while the capsule fades into the
// shelf as a drag summons it.
func (s *State) trayCount(c *ui.Context, semantic theme.Theme, n int, k float32) {
	if n <= 0 {
		return
	}
	line := theme.TextXSmall.LineHeight(s.Settings.UIFontSize)
	ui.Row(c.Key("tray-count")).Height(line).MinWidth(line).Shrink(0).
		PaddingX(5 * k).Radius(line / 2).AlignItems(ui.Center).Justify(ui.Center).
		Background(semantic.Accent.Foreground).IgnoreInput(true).Children(func() {
		components.CenteredLabel(c, fmt.Sprint(n), theme.TextXSmall, semantic.Accent.OnAccent).
			SingleLine().FontFeatures("tnum")
	})
}

// trayRow is a sheet in the tray's shelf: pressed it opens on the
// desk, Cmd- or Shift-pressed it is selected with others, dragged
// out it — and the selection with it — is filed where it is
// dropped, its menu puts it back where it was.
func (s *State) trayRow(c *ui.Context, semantic theme.Theme, sh SheetItem, k float32, animate bool) {
	btn := ui.ButtonBase(c.Key("tray-row-" + sh.ID)).WidthPercent(100).Height(38 * k).Shrink(0).
		PaddingX(10 * k).Gap(8 * k).AlignItems(ui.Center).
		Radius(theme.DefaultControls.Radius * k).FocusRing(false).KeepFocus().Label(sheetTitle(sh)).
		Selected(s.trayIsPicked(sh.ID))
	hover := components.HoverAmount(btn, btn.Hovered(), animate)
	ground := components.Blend(semantic.Surface.Page, semantic.GhostElement.Hover, hover)
	rim := components.Blend(semantic.Border.Variant, semantic.Border.Default, hover)
	if s.trayIsPicked(sh.ID) {
		selection := components.NavigationSelection(c, semantic)
		ground = components.Blend(selection.Picked, selection.PickedHover, hover)
		rim = semantic.Accent.Foreground
	}
	btn.Background(ground).Border(components.Rim, rim)
	dragged := s.dragFrom(btn, sheetDrag{id: sh.ID, tray: true})
	// Selected with the one dragged, it goes too, and dims as it does.
	if d, ok := s.field.drag.(sheetDrag); ok && d.tray && !dragged && slices.Contains(s.carried(d), sh.ID) {
		btn.Opacity(0.4)
	}
	btn.ContextMenu(func(m *ui.Menu) {
		if picked := s.trayPickedIDs(); len(picked) > 1 && s.trayIsPicked(sh.ID) {
			s.sheetsMenu(picked, func() { s.outOfTray(picked) })(m)
			m.Separator()
			if components.MenuItem(m.Item(locales.PutBack()), components.IconUndo).Chosen() {
				s.outOfTray(picked)
			}
			return
		}
		s.moveMenu(m, func(group string) {
			s.moveSheets([]string{sh.ID}, group)
			s.outOfTray([]string{sh.ID})
		}, "")
		m.Separator()
		if components.MenuItemLabel(m.Item(locales.MoveSheetsToTrash(1)), locales.MoveSheetsToTrash(1), components.IconTrash).Danger().Chosen() {
			s.trashSheets([]string{sh.ID})
			s.outOfTray([]string{sh.ID})
		}
		m.Separator()
		if components.MenuItem(m.Item(locales.PutBack()), components.IconUndo).Chosen() {
			s.outOfTray([]string{sh.ID})
		}
	})
	if btn.Clicked() && !s.trayPickRow(sh.ID, btn.ClickModifiers()) {
		s.Library.OpenSheet(sh.ID, btn.ClickModifiers()&ui.Alt != 0)
		s.ShowDesk()
	}
	btn.Children(func() {
		title := semantic.Text.Default
		if s.trayIsPicked(sh.ID) {
			title = semantic.Text.Heading
		}
		components.Label(c, sheetTitle(sh), theme.TextSmall, title).
			Grow(1).MinWidth(0).SingleLine()
		if dragged {
			if n := len(s.carried(sheetDrag{id: sh.ID, tray: true})); n > 1 {
				s.trayCount(c, semantic, n, k)
			}
		}
		if sh.Words > 0 {
			components.Label(c, locales.WordsCount(sh.Words, thousands(sh.Words)), theme.TextXSmall, semantic.Text.Muted).
				SingleLine().Shrink(0).FontFeatures("tnum")
		}
	})
}
