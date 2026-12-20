package shell

import (
	"strconv"
	"strings"
	"time"

	"github.com/caelyreth/incipit/internal/ui/components"
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/caelyreth/incipit/locales"
	"github.com/egoist/mygo/ui"
)

// A list's contents stand at the window's right edge, centred down it
// (field-and-desk.md §4.7.6): a ruler of short ticks on that edge, one
// for each divider, the divider at the list's top marked, scrolling
// where it holds more than its room. The pointer coming near, the ticks
// under it lengthen and brighten, the nearest most and the rest less as
// they go, a wave travelling with it, and a card beside the rail, to
// its left, names the divider under it and what it holds. Pressed, the
// list goes to that divider. An open sheet on the desk shares the same
// ruler along its right margin for its heading outline (pageRail):
// the left edge is where places stand (nav.go), the right where
// position within content is told, in a list and in a page alike.

// railStop is one of the rail's dividers: its name, the group it is if it
// is one, how far down the list it stands, and how many sheets stand
// under it.
type railStop struct {
	name   string
	group  *GroupItem
	y      float32
	sheets int
}

// railState keeps a tick rail's scroll position and last hovered stop across
// frames.
type railState struct {
	scroll ui.ScrollState
	shown  int
}

// railStops appends to stops the dividers of the list f found, laid out
// in frames.
func railStops(stops []railStop, f *found, frames []stageFrame) []railStop {
	for i, wide := range listWide(f.cards) {
		if !wide {
			if n := len(stops); n > 0 {
				for _, id := range f.cards[i].rows {
					if strings.HasPrefix(id, "sheet:") {
						stops[n-1].sheets++
					}
				}
			}
			continue
		}
		b := f.cards[i].kind.(block)
		st := railStop{name: b.section}
		if b.section == "" {
			st.group = b.group
		}
		if st.name == "" {
			st.name = b.name()
		}
		if i < len(frames) {
			st.y = frames[i].Rect.Y
		}
		stops = append(stops, st)
	}
	return stops
}

// Its measures, at the reference type size: a stop's room, a tick at rest
// and at its longest, how far the wave reaches either side of the
// pointer, and the card's width.
const (
	railStep  = 10
	railTick  = 6
	railLong  = 20
	railReach = 56
	railCard  = 240
)

type railSpec struct {
	key   string
	state *railState
	// inset is how far a tick's near edge stands in from the edge the
	// rail stands on: the left, or the right where mirror is set, the
	// ticks then growing leftward and the card standing to their left.
	// width is the strip's width; 0 fills the parent.
	inset, width   float32
	mirror         bool
	top, bottom    float32
	count, current int
	cardWidth      float32 // 0 defaults to railCard*k
	label          func(int) string
	tickWidth      func(int) float32
	onClick        func(int)
	cardBody       func(int)
}

func drawRail(c *ui.Context, semantic theme.Theme, spec railSpec, k float32, animate bool) {
	if spec.count < 2 || spec.bottom-spec.top < railStep*k {
		return
	}
	step := railStep * k
	top, bottom := spec.top, spec.bottom
	if held := step * float32(spec.count); held < bottom-top {
		top += (bottom - top - held) / 2
		bottom = top + held
	}
	// The rail comes in from the edge it stands on.
	from := -8 * k
	if spec.mirror {
		from = 8 * k
	}
	strip := ui.Box(c).Key(spec.key).Absolute().Top(top).Height(bottom - top).
		Role(ui.RoleGroup).Label(locales.Contents()).
		Transition(appearingIf(animate, components.MotionNormal, &ui.Motion{Opacity: 0, X: from}, &ui.Motion{Opacity: 0}))
	if spec.mirror {
		strip.Right(0)
	} else {
		strip.Left(0)
	}
	if spec.width > 0 {
		strip.Width(spec.width)
	} else if spec.mirror {
		strip.Left(0)
	} else {
		strip.Right(0)
	}
	_, py, over := strip.PointerPosition()
	near := map[bool]float32{true: 1}[over]
	if animate {
		near = components.Follow(strip, "near", near, components.MotionQuick)
	}
	along := py + spec.state.scroll.Y
	under := -1
	if over {
		under = max(0, min(spec.count-1, int(along/step)))
		spec.state.shown = under
	}
	current := max(0, min(spec.current, spec.count-1))
	strip.Children(func() {
		ui.Scroll(c).Key("ruler").Fill().Scrollbars(false).TrackScroll(&spec.state.scroll).Children(func() {
			ui.Box(c).Key("ticks").WidthPercent(100).Height(step * float32(spec.count)).Children(func() {
				for i := range spec.count {
					at := step * float32(i)
					wave := near * max(0, 1-abs32(along-(at+step/2))/(railReach*k))
					if i == under {
						wave = near
					}
					baseW := float32(railTick)
					if spec.tickWidth != nil {
						baseW = spec.tickWidth(i)
					}
					btn := ui.ButtonBase(c.Key("rail-" + strconv.Itoa(i))).Absolute().Left(0).Right(0).Top(at).Height(step).
						FocusRing(false).KeepFocus().Label(locales.GoTo(spec.label(i)))
					if btn.Clicked() && spec.onClick != nil {
						spec.onClick(i)
					}
					ink := components.Blend(semantic.Border.Default, semantic.Text.Muted, wave)
					if i == current || i == under {
						ink = components.Blend(ink, semantic.Text.Heading, max(wave, 0.6))
					}
					btn.Children(func() {
						// The tick stands in from its edge by inset, its
						// near edge fixed as the wave lengthens it away
						// from that edge.
						tick := ui.Box(c).Key("tick").Absolute().Top((step - 2*k) / 2).
							Width((baseW + (railLong-baseW)*wave) * k).Height(2 * k).Radius(k).Background(ink)
						if spec.mirror {
							tick.Right(spec.inset)
						} else {
							tick.Left(spec.inset)
						}
					})
				}
			})
		})
	})
	if near < 0.001 {
		return
	}
	shown := max(0, min(spec.state.shown, spec.count-1))
	y := top + step*float32(shown) - spec.state.scroll.Y + step/2
	if animate {
		y = components.Follow(strip, "card-y", y, components.MotionQuick)
	}
	cardW := spec.cardWidth
	if cardW <= 0 {
		cardW = railCard * k
	}
	cardTop := max(spec.top, min(y-24*k, max(spec.top, spec.bottom-72*k)))
	// The card stands clear of the longest tick, on the window's side
	// of the rail: after it at the left, before it at the right. It is
	// anchored from the edge itself, not by a left counted from the
	// strip's width: the rail's parent may be a stand the strip's own
	// width (the list's) or a whole sheet column (the page's), and a
	// left counted from the strip put the page's card off its column's
	// left, clipped away.
	card := ui.Column(c).Key("rail-card").Absolute().Top(cardTop).Width(cardW).
		Padding(12*k).Gap(4*k).Radius(theme.DefaultControls.PanelRadius*k).IgnoreInput(true).AccessHidden(true).ZIndex(1).
		Background(semantic.Surface.Elevated).Border(1, semantic.Border.Variant).Opacity(near)
	if spec.mirror {
		card.Right(spec.inset + (railLong+12)*k)
	} else {
		card.Left(spec.inset + (railLong+12)*k)
	}
	card.Children(func() { spec.cardBody(shown) })
}

// contentsRailView draws the list's rail at the window's right edge,
// centred down it: the mirror of where it stood at the left, before
// the places' capsule took that edge's middle (nav.go). It stands over
// the field under the desk's veil (View), going away with the field
// as the desk comes up, and takes no press while the desk is up or
// coming up. Its room is alike above and below — clear of the title
// line and the view switch in the corner, and of the pill at the
// foot — so the ticks centre on the window itself, scrolling in that
// room where there are more of them than it holds.
func (s *State) contentsRailView(c *ui.Context, semantic theme.Theme, w, h float32, hidden, animate bool) {
	if hidden || !s.field.listed || len(s.field.rail) < 2 {
		return
	}
	k := s.Settings.UIFontSize / theme.DefaultUIFontSize
	// The ticks centre on the right margin's middle line, as they did
	// on the left's: mid in from the edge, the strip reaching a
	// longest tick past them so the pointer finds the wave there, and
	// no further — the field's columns begin a whole margin in, and
	// the strip never reaches them.
	mid := s.fieldMargin(w, h) / 2
	width := mid + (railLong+8)*k
	top := titleLine(c) + 16*k
	// The stand is the rail's room alone, not the window's whole
	// height: a full-height strip at the right edge would stand over
	// the view switch in the corner above it and the pill below,
	// taking presses meant for them — in a list, where the rail
	// stands, the switch could not be pressed back to the field.
	box := ui.Box(c).Key("contents-rail-stand").Absolute().Top(top).Right(0).Size(width, h-2*top).
		IgnoreInput(s.OnDesk())
	box.Children(func() {
		s.contentsRail(c, semantic, mid, width, 0, h-2*top, k, animate)
	})
}

// contentsRail draws the list's rail about the right margin's middle
// line mid in from the edge, in the room between top and bottom, the
// strip width wide.
func (s *State) contentsRail(c *ui.Context, semantic theme.Theme, mid, width, top, bottom, k float32, animate bool) {
	stops := s.field.rail
	if !s.field.listed || len(stops) < 2 {
		return
	}
	current := 0
	for i, st := range stops {
		if st.y <= s.field.scroll+1 {
			current = i
		}
	}
	drawRail(c, semantic, railSpec{
		key: "contents-rail", state: &s.field.railState, mirror: true,
		inset: mid - railTick*k/2, width: width, top: top, bottom: bottom,
		count: len(stops), current: current,
		label:   func(i int) string { return stops[i].name },
		onClick: func(i int) { s.field.home, s.field.homeTo = true, max(s.field.lo, min(stops[i].y, s.field.hi)) },
		cardBody: func(shown int) {
			st := stops[shown]
			ui.Row(c).Key("name").Gap(8 * k).AlignItems(ui.Center).Children(func() {
				if g := st.group; g != nil {
					ui.Icon(c, groupIcon(*g).SVG()).FontSize(15 * k).TextColor(groupInk(semantic, *g, semantic.Icon.Muted)).Shrink(0)
				}
				components.CenteredLabel(c, st.name, theme.TextDefault, semantic.Text.Heading).MinWidth(0)
			})
			components.CenteredLabel(c, locales.SheetsTotal(st.sheets, thousands(st.sheets)), theme.TextSmall, semantic.Text.Muted).FontFeatures("tnum")
		},
	}, k, animate)
}

// pageRail draws the active sheet's in-page outline ruler along its
// column's right margin — the window's right edge where one sheet
// stands, the active lane's where several do — mirroring the list
// rail: ticks anchored at that edge lengthening leftward under the
// pointer, the preview card standing to their left, clear of the
// head's close button above and the statistics below by its bounds.
func (s *State) pageRail(c *ui.Context, semantic theme.Theme, column string, colW, textMargin, topBound, bottomBound, k float32, animate bool) {
	items := s.Outline
	if len(items) < 2 || textMargin < 28*k {
		return
	}
	if s.desk.railColumn != column {
		s.desk.railColumn, s.desk.rail = column, railState{}
	}
	minLevel, maxLevel := items[0].Level, items[0].Level
	for _, it := range items[1:] {
		minLevel, maxLevel = min(minLevel, it.Level), max(maxLevel, it.Level)
	}
	stripW := min(laneWidth*k, textMargin)
	right := min(16*k, max(8*k, (stripW-12*k)/2))
	drawRail(c, semantic, railSpec{
		key: "page-outline-rail", state: &s.desk.rail, mirror: true,
		inset: right, width: stripW, top: topBound, bottom: bottomBound,
		count: len(items), current: s.OutlineCurrent,
		cardWidth: min(railCard*k, max(120*k, colW-(right+(railLong+12)*k)-16*k)),
		label:     func(i int) string { return items[i].Title },
		tickWidth: func(i int) float32 {
			if minLevel == maxLevel {
				return railTick
			}
			switch max(0, items[i].Level-minLevel) {
			case 0:
				return 12
			case 1:
				return 8
			default:
				return railTick
			}
		},
		onClick: func(i int) {
			if s.GoToOutline != nil {
				s.GoToOutline(items[i].Node)
			}
		},
		cardBody: func(shown int) {
			if parent := outlineParent(items, shown); parent != "" {
				components.Label(c, parent, theme.TextSmall, semantic.Text.Muted).MaxLines(1)
			}
			components.Label(c, items[shown].Title, theme.TextDefault, semantic.Text.Heading).MaxLines(2)
		},
	}, k, animate)
}

func outlineParent(items []OutlineItem, index int) string {
	for i := index - 1; i >= 0; i-- {
		if items[i].Level < items[index].Level {
			return items[i].Title
		}
	}
	return ""
}

// appearingIf is appearing while animate, else at once.
func appearingIf(animate bool, d time.Duration, enter, exit *ui.Motion) ui.ElementTransition {
	if !animate {
		return ui.ElementTransition{Duration: 1}
	}
	return appearing(d, enter, exit)
}
