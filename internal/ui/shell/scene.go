package shell

import (
	"math"
	"time"

	"github.com/caelyreth/incipit/internal/ui/components"
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/caelyreth/incipit/locales"
	"github.com/egoist/mygo/ui"
)

// The window looks at the field or at the desk (buildStage). The field
// is where the window opens and where it comes back to: a sheet opened
// goes to the desk, and the desk left, or its last sheet closed, comes
// back to the field. The desk stays hidden on the field. Opening a sheet
// grows it from that sheet's visible row, while the field fades away;
// leaving shrinks it back toward that captured place.

// The field stays at its home coordinates and fades beneath the desk.
// There is no lateral shelf motion to undo when the document returns.
var aside = stageAside{Dim: 1}

// OnDesk reports whether the window looks at the desk, or is going there.
func (s *State) OnDesk() bool { return s.onDesk && len(s.Open) > 0 }

// ShowDesk has the window go to the desk, its sheet in front taking the
// keyboard, where there is one open.
func (s *State) ShowDesk() {
	s.desk.closeAfterReturn = ""
	if len(s.Open) == 0 {
		return
	}
	if !s.OnDesk() {
		s.rememberDeskOrigin("sheet:" + s.ActivePage)
	}
	s.onDesk = true
	s.field.focus = false
	s.desk.claim = s.ActiveColumn
}

// ShowField has the window go to the field, its pill taking the keyboard.
func (s *State) ShowField() {
	if s.OnDesk() {
		s.shieldViewSwitch()
	}
	s.onDesk, s.field.rerank = false, true
	s.field.focus = true
}

// SearchCommands has the window go to the field, the pill set to name the
// app's commands.
func (s *State) SearchCommands() {
	s.ShowField()
	s.setWords(">")
}

// deskEscape returns to the underlying field with one Escape. Temporary
// editor controls and the column switcher may dismiss themselves first.
func (s *State) deskEscape(c *ui.Context) {
	if !s.OnDesk() || !c.Shortcut(0, ui.KeyEscape) {
		return
	}
	if s.desk.switcher.open {
		s.closeSwitcher()
		return
	}
	s.escapeUp()
}

// escapeUp returns one step along the way the user actually came: from
// the desk to the field it was opened over, and in the field to the
// previous place in its history (escapeBack).
func (s *State) escapeUp() {
	if s.OnDesk() {
		s.returnToField()
	} else {
		s.escapeBack()
	}
	s.field.focus = false
	s.field.quiet = true
}

// returnToField goes back from the desk to the field, the keyboard with
// the field, not its pill: going back is not setting out to search.
func (s *State) returnToField() {
	if s.OnDesk() {
		s.shieldViewSwitch()
	}
	s.onDesk, s.field.rerank = false, true
	s.field.quiet = true
}

// ToggleField goes to the field from the desk, and back: arriving at the
// field as every way back does (returnToField), the keyboard with the
// field.
func (s *State) ToggleField() {
	if s.OnDesk() {
		s.returnToField()
		return
	}
	s.ShowDesk()
}

// viewFrameMax is the most scene time one frame may advance: two
// frames at 60Hz. A frame that takes longer to build or present than
// that — the field rebuilding beneath a fullscreen desk on the way
// home — must not spend the whole transition unseen and flash
// straight to the field; it advances this much and the spring
// carries on from there.
const viewFrameMax = 32 * time.Millisecond

// viewAt is the scene's place between field (0) and desk (1), on a
// critically damped spring of the scene's own duration, the same in
// both directions so opening and returning share their speed and
// settling. It steps on its own clock rather than a wall-clock
// animation: each frame advances at most viewFrameMax, however long
// the frame itself took, so a slow first frame cannot swallow the
// shrink home. A fresh transition from rest also stands still for
// its first frame, while the field builds beneath the opaque veil
// (view.go), and only then starts moving — the clock starts after
// that frame is presented, not before it is built.
func (s *State) viewAt(c *ui.Context, w float32, animate bool) float32 {
	target := float32(0)
	if s.OnDesk() {
		target = 1
	}
	now := c.Now()
	s.viewHolding = false
	if !animate {
		s.view, s.viewVel, s.viewTarget, s.viewLast = target, 0, target, now
		return target
	}
	if s.viewLast.IsZero() {
		s.viewLast = now
	}
	if target != s.viewTarget {
		fresh := math.Abs(s.viewVel) < 0.01 && math.Abs(float64(s.view-(1-target))) < 0.001
		s.viewTarget = target
		if fresh {
			s.viewHolding = true
			s.viewLast = now
			c.AnimationFrame()
			return s.view
		}
	}
	dt := min(max(now.Sub(s.viewLast), 0), viewFrameMax).Seconds()
	s.viewLast = now
	if dt > 0 && (s.view != target || s.viewVel != 0) {
		// Critically damped, response MotionScene: omega is
		// 2pi over the duration, as a spring's duration names it.
		omega := 2 * math.Pi / components.MotionScene.Seconds()
		d := float64(s.view - target)
		decay := math.Exp(-omega * dt)
		carry := s.viewVel + omega*d
		s.view = target + float32((d+carry*dt)*decay)
		s.viewVel = (s.viewVel - omega*carry*dt) * decay
		precision := 0.25 / float64(max(w, 1))
		if math.Abs(float64(s.view-target)) <= precision && math.Abs(s.viewVel) <= max(precision*omega, 0.005) {
			s.view, s.viewVel = target, 0
		}
	}
	if s.view != target {
		c.AnimationFrame()
	}
	return s.view
}

// The return's last portion hands the desktop rendering back to the field's
// card instead of cutting between them.
const deskReturnHandoff = 0.08

// Reveal the home row once the moving preview is already almost transparent.
// Finish the visual handoff before the spring spends its last frames settling.
const deskReturnRowReveal = 0.02

func deskSourceVisibility(at float32) float32 {
	return components.Smoothstep(1 - at/deskReturnRowReveal)
}

// Keep full-size prose sharp until the return has visibly started moving.
const deskReturnSnapshotStart = 0.98

// Leave the original row visible until expansion has begun, then reveal the
// live desk early in the flight. This changes visibility, never text quality.
const deskOpenRevealStart = 0.025
const deskOpenRevealEnd = 0.25

func deskVisibility(onDesk bool, at float32) float32 {
	if onDesk {
		return components.Smoothstep((at - deskOpenRevealStart) / (deskOpenRevealEnd - deskOpenRevealStart))
	}
	return components.Smoothstep(at / deskReturnHandoff)
}

// rememberDeskOrigin captures the last visible position before opening a
// sheet. It is deliberately kept separate from the moving field below it.
func (s *State) rememberDeskOrigin(id string) {
	if s.OnDesk() {
		return
	}
	r, ok := s.field.rowWindows[id]
	w, h := s.desk.window.W, s.desk.window.H
	if !ok || r.Empty() || w <= 0 || h <= 0 {
		return
	}
	s.desk.origin = stageRect{X: r.X / w, Y: r.Y / h, W: r.W / w, H: r.H / h}
}

// deskRest is the selected sheet's rectangle in the window. Commands
// without a visible source start centrally, never from an exposed shelf.
func (s *State) deskRest(w, h float32) stageRect {
	if r := s.desk.origin; !r.Empty() {
		return stageRect{X: r.X * w, Y: r.Y * h, W: r.W * w, H: r.H * h}
	}
	k := s.Settings.UIFontSize / theme.DefaultUIFontSize
	pw, ph := min(320*k, w*0.6), min(96*k, h*0.3)
	return stageRect{X: (w - pw) / 2, Y: (h - ph) / 2, W: pw, H: ph}
}

// deskFrame is how the desk is cut away from filling the window: the
// radius of its corners, and the width and color of its edge, in its own
// points.
type deskFrame struct {
	corner, width float32
	edge          ui.Color
}

// leanDesk places the desk's viewport in window coordinates. Its rounded
// clip stays outside the scaled content, so the GPU can evaluate it directly
// instead of rebuilding a window-sized offscreen mask as the desk grows.
// The content keeps its full layout size and scales inside this viewport.
func (s *State) leanDesk(area ui.Element, semantic theme.Theme, look stageLook, upright, w, h float32) deskFrame {
	var frame deskFrame
	if upright < 1 {
		// Its corners and edge are drawn as the tray's and the kept box's
		// are, in the window's points however small it stands; empty, its
		// dashed outline is its edge (deskEmpty).
		k := s.Settings.UIFontSize / theme.DefaultUIFontSize
		away := 1 - upright
		frame.corner, frame.width = deskCorner(k, away), 1
		if edge := deskEdge(away); edge > 0 && len(s.Open) > 0 {
			line := semantic.Border.Default
			frame.edge = line.Alpha(float32(line.A) / 255 * edge)
		}
		size := look.Viewport
		if size.W <= 0 || size.H <= 0 {
			size = stageSize{W: w * look.Scale, H: h * look.Scale}
		}
		area.Size(size.W, size.H).
			Translate(look.Offset.X+(w-size.W)/2,
				look.Offset.Y+(h-size.H)/2).Radius(frame.corner)
	}
	if s.OnDesk() {
		return frame
	}
	area.Cursor(ui.CursorPointer).Role(ui.RoleButton)
	if len(s.Open) == 0 {
		area.Label(locales.NewSheetOnDesk())
		if area.Clicked() && s.Library != nil {
			s.Library.NewSheet(s.CurrentGroup(), Last)
			s.ShowDesk()
		}
		return frame
	}
	area.Label(locales.GoToDesk())
	if area.Clicked() {
		s.ShowDesk()
	}
	area.ContextMenu(s.openSheetsMenu)
	return frame
}

// deskCorner is how round the desk's corners are, in the window's points,
// at away from filling it (1 resting in its lane, 0 filling the window):
// as round as the shelves in the lane, squaring over the last of the way
// up, so they come to the window's own corners without a seam of the
// field showing between, nor a jump as the desk arrives.
func deskCorner(k, away float32) float32 {
	return laneRadius * k * components.Smoothstep(away/deskSquaring)
}

// deskEdge is how much of its line the desk shows at away from filling
// the window: gone early on the way up, before it nears the window's own
// edges, and coming back late on the way down.
func deskEdge(away float32) float32 {
	return components.Smoothstep((away - deskEdgeGone) / (1 - deskEdgeGone - deskEdgeFull))
}

// deskSquaring is how much of the way up the desk's corners square over;
// deskEdgeGone how far from the window its line is gone, and deskEdgeFull
// how near its lane it is whole.
const deskSquaring, deskEdgeGone, deskEdgeFull = 0.35, 0.6, 0.1

// openSheetsMenu lists the sheets open on the desk, in their order, the
// one in front checked: chosen, the desk comes up on it. It says what the
// desk resting in its lane holds, which is too small to read.
func (s *State) openSheetsMenu(m *ui.Menu) {
	for _, page := range s.Open {
		title := page.Title
		if title == "" {
			title = locales.Untitled()
		}
		if m.Item(title).ID("open-" + page.Column).Checked(page.Column == s.ActiveColumn).Chosen() {
			if s.SelectColumn != nil {
				s.SelectColumn(page.Column)
			}
			s.ShowDesk()
		}
	}
	m.Separator()
	s.verbItem(m, "page.new", locales.NewSheet(), components.IconNewSheet, s.Library != nil, func() {
		s.Library.NewSheet(s.CurrentGroup(), Last)
		s.ShowDesk()
	})
}
