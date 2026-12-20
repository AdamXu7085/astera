package shell

import (
	"github.com/caelyreth/incipit/internal/ui/components"
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

// chromeButton is one of the shell's icon buttons on the desk's column
// heads: subtle, its glyph in the icons' muted ink (16 at the reference
// type size), at the type size around it (components.UIFontSize). label
// names it; tooltip is what its hint says, the label when empty, binding
// its key and side where the hint stands.
type chromeButton struct {
	key, label, tooltip string
	binding             string
	side                components.HintSide
	icon                components.IconName
	action              func()
}

func (b chromeButton) view(c *ui.Context, semantic theme.Theme, animate bool) ui.Element {
	tooltip := b.tooltip
	if tooltip == "" {
		tooltip = b.label
	}
	action := b.action
	if action == nil {
		action = func() {}
	}
	return components.IconButton{
		Key: b.key, Label: b.label, Tooltip: tooltip, Binding: b.binding, HintSide: b.side, Icon: b.icon.SVG(),
		Style: components.SubtleButton, Size: components.MediumButton,
		IconSize: 16 * components.UIFontSize(c) / theme.DefaultUIFontSize, IconColor: semantic.Icon.Muted,
		Animate: animate, Action: action, Capsule: true,
	}.View(c, semantic)
}

// laneCircleButton is a capsule place sized size wide, its glyph standing
// directly in the capsule with no plate of its own — the capsule is the
// plate now — its hint, hint and its key binding, standing past it, into
// the field. The fill is the capsule's one sliding circle (nav.go);
// on is how far that circle stands behind this place, so the glyph
// turns inverse as it arrives and back as it leaves, as the view
// switch's choices do. The pointer on a place the fill is not behind,
// a ghost of one.
func laneCircleButton(c *ui.Context, semantic theme.Theme, key string, icon components.IconName, label, hint, binding string, selected bool, on, size float32, animate bool) ui.Element {
	return laneCircleButtonState(c, semantic, key, icon, label, hint, binding, selected, false, on, size, animate)
}

// laneCircleButtonState is laneCircleButton, greyed and taking no press
// while disabled.
func laneCircleButtonState(c *ui.Context, semantic theme.Theme, key string, icon components.IconName, label, hint, binding string, selected, disabled bool, on, size float32, animate bool) ui.Element {
	btn := ui.ButtonBase(c.Key(key)).Size(size, size).Radius(size / 2).
		AlignItems(ui.Center).Justify(ui.Center).FocusRing(false).KeepFocus().Label(label).Selected(selected).
		Disabled(disabled)
	components.Hint(c, semantic, btn, hint, binding, components.HintAfter)
	hover := components.HoverAmount(btn, !disabled && btn.Hovered(), animate)
	if disabled {
		btn.Opacity(components.DisabledOpacity)
	}
	ink := components.Blend(semantic.Icon.Muted, semantic.Text.OnInverse, on)
	btn.Background(components.Blend(semantic.GhostElement.Hover.Alpha(0), semantic.GhostElement.Hover, hover*(1-on)))
	btn.Children(func() {
		ui.Icon(c, icon.SVG()).FontSize(size / 2).TextColor(ink)
	})
	return btn
}

// miniCloseButton renders a compact round × icon button with a faded hover
// fill, used on kept bookmarks and query ribbons.
func miniCloseButton(
	c *ui.Context,
	semantic theme.Theme,
	key, label, tooltip string,
	size, glyph float32,
	ink, hoverFill ui.Color,
	animate bool,
	onClick func(),
) ui.Element {
	btn := ui.ButtonBase(c.Key(key)).Size(size, size).Radius(size / 2).
		AlignItems(ui.Center).Justify(ui.Center).FocusRing(false).KeepFocus().
		Label(label)
	components.Hint(c, semantic, btn, tooltip, "", components.HintAbove)
	near := components.HoverAmount(btn, btn.Hovered(), animate)
	btn.Background(components.Blend(hoverFill.Alpha(0), hoverFill, near))
	if btn.Clicked() && onClick != nil {
		onClick()
	}
	btn.Children(func() {
		ui.Icon(c, components.IconClose.SVG()).FontSize(glyph).TextColor(ink)
	})
	return btn
}
