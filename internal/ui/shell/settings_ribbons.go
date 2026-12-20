package shell

import (
	"github.com/caelyreth/incipit/internal/ui/components"
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

const settingsRibbonGap = 4

type ribbonMotion struct {
	active, leaving bool
	shown           float32
}

type settingsRibbonPair struct {
	parentX  float32
	category ribbonPlace
}

type settingsSplit struct {
	active, closing           bool
	parent, child             int
	parentX, childX, childInk float32
	outgoing                  ribbonPlace
}

func (split settingsSplit) ribbon(i int, p ribbonPlace) (ribbonPlace, ribbonMotion) {
	if split.active {
		switch i {
		case split.parent:
			p.x = split.parentX
			return p, ribbonMotion{active: true, shown: 1}
		case split.child:
			p.x = split.childX
			return p, ribbonMotion{active: true, leaving: split.closing, shown: split.childInk}
		}
	}
	return p, ribbonMotion{}
}

// settingsRibbonSplit keeps both labels on a shared clock. A new category
// starts inside Settings. After navigation back, the outgoing category follows
// the same curve into Settings while the field already shows the parent page.
func (s *State) settingsRibbonSplit(c *ui.Context, semantic theme.Theme, rail ui.Element, places []ribbonPlace, k float32, animate bool) settingsSplit {
	parent, child := -1, -1
	if s.InSettings() {
		for i, p := range places {
			if p.kind != ribbonCondition {
				continue
			}
			switch conditionKey(p.text) {
			case "settings":
				parent = i
			case "in":
				child = i
			}
		}
	}
	const clock = "settings-split"
	pair := &s.field.settingsPair
	if parent < 0 || (child >= 0 && (places[parent].y != places[child].y || places[parent].x >= places[child].x)) {
		*pair = settingsRibbonPair{}
		return settingsSplit{}
	}
	root := places[parent]
	closing := child < 0
	center := root.x + root.w/2
	target := float32(0)
	if closing {
		if pair.category.text == "" {
			return settingsSplit{}
		}
		root.x = pair.parentX
	} else {
		category := places[child]
		if pair.category.text != category.text {
			rail.Jump(clock, 0)
		}
		*pair = settingsRibbonPair{parentX: root.x, category: category}
		center = (root.x + category.x + category.w) / 2
		target = 1
	}
	t := target
	if animate {
		t = max(0, min(1, rail.AnimateTo(clock, target, components.Glide(components.MotionScene))))
	} else {
		rail.Jump(clock, t)
	}
	if closing && t <= 0 {
		*pair = settingsRibbonPair{}
		return settingsSplit{}
	}
	category := pair.category
	category.y = root.y
	h := ribbonH * k
	rootX := stageLerp(center-root.w/2, root.x, t)
	childCenter := stageLerp(center, category.x+category.w/2, t)
	childGrowth := components.Smoothstep((t - 0.25) / 0.70)
	childWidth := stageLerp(min(h, root.w, category.w), category.w, childGrowth)
	childLeft := childCenter - childWidth/2
	fill := s.conditionLook(semantic, root.text).fill
	width := max(root.w, childLeft+childWidth-rootX)
	drawCapsules := closing || t < 1
	ui.Box(c.Key("settings-split-fill")).Absolute().Left(rootX).Top(root.y).Size(width, h).
		IgnoreInput(true).Opacity(s.field.offered).Draw(func(p *ui.Painter, r ui.Rect) {
		parent := ui.Rect{X: r.X, Y: r.Y, W: root.w, H: h}
		child := ui.Rect{X: r.X + childLeft - rootX, Y: r.Y, W: childWidth, H: h}
		paintSettingsRibbonJoin(p, r, parent, child, fill, drawCapsules, settingsRibbonGap*k)
	})
	if !drawCapsules {
		return settingsSplit{}
	}
	// Keep the new icon and text clear of the parent's close button.
	return settingsSplit{active: true, closing: closing, parent: parent, child: child, parentX: rootX,
		childX: childCenter - category.w/2, childInk: components.Smoothstep((t - 0.74) / 0.22), outgoing: category}
}

func paintSettingsRibbonJoin(p *ui.Painter, bounds, parent, child ui.Rect, fill ui.Color, drawCapsules bool, gap float32) {
	var capsules ui.Path
	appendRibbonCapsule(&capsules, parent)
	appendRibbonCapsule(&capsules, child)
	space := child.X - (parent.X + parent.W)
	if space <= 0 {
		// Fill the overlapping shape once so the tint stays even.
		appendRibbonJoin(&capsules, parent, child)
		p.FillPath(&capsules, fill)
		return
	}
	if drawCapsules {
		// At rest the buttons draw their usual fills and hover states.
		p.FillPath(&capsules, fill)
	}
	// Cut the capsules out of the bridge so its tint never darkens their edges.
	x, y := bounds.X, bounds.Y
	w, height := bounds.W, bounds.H
	capsules.MoveTo(x, y).LineTo(x+w, y).LineTo(x+w, y+height).LineTo(x, y+height).Close().FillRule(ui.EvenOdd)
	var join ui.Path
	appendRibbonJoin(&join, parent, child)
	strength := stageLerp(1, 0.38, components.Smoothstep(space/gap))
	p.ClipPath(&capsules, func() { p.FillPath(&join, fill.Alpha(strength)) })
}

func appendRibbonJoin(path *ui.Path, parent, child ui.Rect) {
	// Join the two rounded shoulders with one cubic per edge, tangent to
	// each capsule at its attachment point.
	const sin, cos = 0.8, 0.6
	parentRadius := min(parent.W, parent.H) / 2
	childRadius := min(child.W, child.H) / 2
	left := parent.X + parent.W - parentRadius*(1-cos)
	right := child.X + childRadius*(1-cos)
	if right <= left {
		return
	}
	parentInset, childInset := parentRadius*(1-sin), childRadius*(1-sin)
	parentTop, childTop := parent.Y+parentInset, child.Y+childInset
	parentBottom, childBottom := parent.Y+parent.H-parentInset, child.Y+child.H-childInset
	// Extend the tangent handles to give the shorter bridge a deeper bow.
	dx := (right - left) * 0.44
	dy := dx * (cos / sin)
	path.MoveTo(left, parentTop).
		CubeTo(left+dx, parentTop+dy, right-dx, childTop+dy, right, childTop).
		LineTo(right, childBottom).
		CubeTo(right-dx, childBottom-dy, left+dx, parentBottom-dy, left, parentBottom).
		Close()
}

func appendRibbonCapsule(path *ui.Path, box ui.Rect) {
	x, y, w, h := box.X, box.Y, box.W, box.H
	r := min(w, h) / 2
	d := r * 0.552285
	l, right, bottom := x+r, x+w-r, y+h
	path.MoveTo(l, y).LineTo(right, y).
		CubeTo(right+d, y, x+w, y+r-d, x+w, y+r).
		LineTo(x+w, bottom-r).
		CubeTo(x+w, bottom-r+d, right+d, bottom, right, bottom).
		LineTo(l, bottom).
		CubeTo(l-d, bottom, x, bottom-r+d, x, bottom-r).
		LineTo(x, y+r).
		CubeTo(x, y+r-d, l-d, y, l, y).Close()
}
