package components

import (
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/egoist/mygo/ui"
)

// Menus has the window show its popup menus as Astera does on its
// platform (menuPresentation): drawn in flyouts of the window, as
// macOS's stand, unless the system's are chosen there — the raised
// surface over the system's material, letting a little of it through
// (menuOverMaterial), a hairline rim in the theme's ink, the row under
// the pointer washed in the words' ink. No thick glass edge, no wide
// shadow: a menu is a slip of the same paper as the cards.
func Menus(c *ui.Context, semantic theme.Theme, drawn bool) {
	presentation := menuPresentation
	if drawn {
		presentation = ui.FlyoutMenus
	}
	c.SetMenuPresentation(presentation)
	if presentation == ui.SystemMenus {
		return
	}
	scale := UIFontSize(c)
	// The words a step under a row's, as a menu's are under a list's; the
	// rows a line high and a little more, rounded within the panel's
	// corners, a few points in from them. Across, the theme's padding,
	// which a palette's swatches line up by.
	size, line := menuText*scale/theme.DefaultUIFontSize, theme.RowTitle.LineHeight(scale)
	// The inset and the rows' padding put a row at 28 at the reference
	// size, near the controls' density, and the panel's corners at the
	// cards' 22, the highlight's rounding concentric within them.
	inset := theme.Space06.DIPs(scale) + 1
	pad := theme.Space04.DIPs(scale)
	across := 2 * c.Theme().Spacing
	itemRadius := (line + 2*pad) / 2
	panelRadius := itemRadius + inset + Rim
	// The rim, the lines between groups and the wash are the words' ink,
	// faint: light on a dark menu, dark on a light one, as the system's.
	// The rim is the faintest of the three: it only tells the paper from
	// what is under it, and anything stronger reads as a drawn outline.
	ink := semantic.Text.Default
	rim, rule, wash := ink.Alpha(0.06), ink.Alpha(0.12), ink.Alpha(0.1)
	// The shadow is the hover lift's, at full lift and no more: the
	// drawn menu's own is a concentrated ring (fall 6, blur 20, no
	// spread, near a fifth black) which with the rim and the material's
	// edge stacks into a thick bold outline. NoShadow takes that one
	// away; in its place a faint pool below the panel, drawn in so it
	// never rings it. In the dark it needs more ink to be felt, as the
	// lift's does: the words' ink is light there.
	k := scale / theme.DefaultUIFontSize
	shadowAlpha := menuShadowAlpha(ink)
	c.SetMenuStyle(ui.PopoverMenuOptions{
		Panel: func(panel ui.Element) {
			ElevatedSurface(panel, semantic, scale, PopoverElevation).Radius(panelRadius).Padding(inset).Border(Rim, rim).
				NoShadow().Shadow(0, 5*k, 14*k, -3*k, ui.RGB(15, 23, 42).Alpha(shadowAlpha))
		},
		Item: func(item ui.Element) {
			item.Radius(itemRadius).FontSize(size).FixedLineHeight(line).Padding(pad, across)
			if item.Highlighted() {
				item.Background(wash)
			}
		},
		Highlight:    ui.SurfaceHighlight,
		Radius:       panelRadius,
		Separator:    rule,
		OverMaterial: menuOverMaterial,
	})
}

// menuOverMaterial is how much of the raised surface a menu stands on over
// the system's material behind its flyout: nearly all of it. The material
// blurs what is behind, which over a dark page of text is a flat grey
// streaked with its lines; let through by half, as by default, the menu
// reads as that grey, lighter than what is raised and smudged. What shows
// of it at the panel's edge is a second rim inside the first, so only a
// trace is left: enough frost to feel the field's colors through the
// paper, never enough to outline it.
const menuOverMaterial = 0.92

// menuText is the size of a menu's words at the default UI size, as
// macOS's menus set theirs.
const menuText = 13

// menuShadowAlpha is how dark a menu's shadow stands, by its words'
// ink: the hover lift's own alphas, more in the dark, where the ink
// is light and a shadow needs more to be felt at all.
func menuShadowAlpha(ink ui.Color) float32 {
	if int(ink.R)+int(ink.G)+int(ink.B) > 384 {
		return liftAlphaDark
	}
	return liftAlpha
}
