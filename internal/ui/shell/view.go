package shell

import (
	"github.com/caelyreth/incipit/internal/ui/components"
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

// FocusWithin reports whether the keyboard focus is anywhere in the shell,
// what floats over it among it: a press on what takes no focus, as a
// pane's background, leaves it nowhere.
func (s *State) FocusWithin(c *ui.Context) bool {
	return s.root.FocusWithin(c) || s.dockHandle.FocusWithin(c)
}

// Typing reports whether a field of the shell is open for typing, or about
// to take the focus as it opens: a sheet's find, the pill on the field, or
// a group's name being written.
func (s *State) Typing() bool {
	return s.FindRequested || s.finder.open || !s.OnDesk() || s.field.renaming != ""
}

// View draws the field and the desk where the window looks (scene.go),
// and the writing actions floating over them.
func (s *State) View(c *ui.Context) {
	semantic, changing := s.Colors.At(s.Settings, c.Now())
	c.SetTheme(s.Settings.MyGoThemeFor(semantic))
	components.Menus(c, semantic, s.Settings.DrawnMenus)
	if changing {
		c.AnimationFrame()
	}
	if wait := s.follow(c.Now()); wait > 0 {
		c.After(wait)
	}
	w, h := c.Size()
	s.desk.window = stageSize{W: w, H: h}
	s.keepDesk()
	layout := theme.DefaultLayout
	root := ui.Box(c).Fill().Background(semantic.Surface.Background).Clip().Bind(&s.root).ObserveInput(s.dragInput)
	animate := s.animate(c)
	s.deskEscape(c)
	s.field.drag, s.field.dragNext = s.field.dragNext, nil
	at := s.viewAt(c, w, animate)
	root.Children(func() {
		// On a fresh return's holding frame the field builds beneath
		// the opaque veil, warming its cards before the shrink
		// starts, instead of rebuilding mid-flight (scene.go viewAt).
		hidden := at >= 0.999 && !s.viewHolding
		fieldAnimate := animate && !s.field.hidden
		look := buildStage(w, h, at, stageRect{W: w, H: h}, aside).Field
		s.fieldView(c, semantic, look, s.laneRoom(), w-2*s.laneRoom(), h, hidden, fieldAnimate)
		s.fieldLaneView(c, semantic, look, w, h, hidden, fieldAnimate)
		// The list's contents rail stands at the right edge, centred
		// down the window, under the veil (rail.go). It is built before
		// the view switch, so the corner's press is the switch's.
		s.contentsRailView(c, semantic, w, h, hidden, fieldAnimate)
		// The view switch stands in the top-right corner over the field,
		// under the veil, so it fades with the field as the desk comes up.
		s.viewSwitchView(c, semantic, w, h, hidden, fieldAnimate)
		// The places' capsule stands at the left edge over the field,
		// under the veil likewise, so it too goes away as the desk
		// comes up and writing is left alone (nav.go).
		s.navCapsuleView(c, semantic, w, h, hidden, fieldAnimate)
		// The tray stands at the bottom-right over the field, under
		// the veil likewise: carrying sheets it rises there, holding
		// them it stays as a capsule across places, and as the desk
		// comes up it goes with the field (tray.go).
		s.trayDockView(c, semantic, w, h, hidden, fieldAnimate)
		scene := buildStage(w, h, at, s.deskRest(w, h), aside)
		scene.Desk.Shown = deskVisibility(s.OnDesk(), at)
		if at > 0.001 {
			// The field darkens behind the desk coming up: a veil over it,
			// so the field is not painted anew each frame of the way.
			ui.Box(c).Key("veil").Absolute().Top(0).Left(0).Size(w, h).IgnoreInput(true).
				Background(semantic.Surface.Background.Alpha(1 - scene.Field.Shown))
		}
		// No resting desk or tray peeks into the home page. Build the desk
		// only when opening, writing, or returning to the selected sheet.
		if at > 0.001 || s.OnDesk() {
			s.deskView(c, semantic, layout, scene, w, h, animate)
		}
		// The shield over the view switch's corner stands over the desk's
		// return too, so the close's second press falls on nothing while
		// the desk is still shrinking beneath it (list.go).
		s.viewSwitchShieldView(c)
		components.Floating(c, func() {
			if len(s.desk.columns) > 0 && s.view > 0.5 {
				s.dock(c, semantic)
			}
		})
	})
	s.infoView(c, semantic, animate)
	s.textFocused = c.FocusTakesText()
	if s.finishReturnClose() {
		c.Services().Invalidate()
	}
}
