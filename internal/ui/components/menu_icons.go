package components

import (
	"image"
	"image/color"
	"sync"

	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// menuIcons keeps every icon a menu has shown: the menus hold them weakly.
var menuIcons sync.Map

// MenuIcon is the icon as a menu's item shows it beside its words: a
// template, tinted as the words are, drawn once and kept. It is nil where
// it cannot be drawn, and the item then shows none.
func (n IconName) MenuIcon() ui.MenuIcon {
	if icon, ok := menuIcons.Load(n); ok {
		return icon.(ui.MenuIcon)
	}
	icon, err := mygo.NewMenuIconSVG(n.SVG(), true)
	if err != nil {
		return nil
	}
	menuIcons.Store(n, ui.MenuIcon(icon))
	return icon
}

// MenuItem names the icon n its row would wear. A menu is words
// first: an icon on every row is nine small pictures each asking to
// be looked at, and the menu reads noisy. Only the rows a hand
// reaches for by shape keep theirs — the trash, and export — as
// Finder's menus keep a few and let the rest stand as words in one
// quiet column. Those rows are built with MenuItemLabel, which needs
// the words; a kept icon named here alone shows none, rather than
// bringing back the reserved gutter MenuItemLabel exists to remove.
// Callers still name their row's icon, so the choice lives here,
// once, for every menu.
func MenuItem(it *ui.MenuItem, n IconName) *ui.MenuItem {
	return it
}

// MenuItemLabel is MenuItem for a row whose words are label: where
// the icon earns its place it stands in the row's content, at the
// same left edge the other rows' words stand at, the words after it
// — as Finder's menus align, iconless words flush left and an icon
// flush left with its words behind it. A platform icon instead
// reserves its gutter on every row of the menu, indenting all the
// words a column in from where they should start. The system's
// menus show the label alone, without the content, which is the
// same quiet column.
func MenuItemLabel(it *ui.MenuItem, label string, n IconName) *ui.MenuItem {
	if !menuIconKept(n) {
		return it
	}
	return it.Content(func(x ui.MenuItemContent) {
		scale := UIFontSize(x.Context)
		ui.Row(x.Context).AlignItems(ui.Center).Gap(theme.Space08.DIPs(scale)).Shrink(0).Children(func() {
			ui.Icon(x.Context, n.SVG()).FontSize(menuIconSize * scale / theme.DefaultUIFontSize).TextColor(x.Text).Shrink(0)
			ui.Text(x.Context, label).FontSize(menuText * scale / theme.DefaultUIFontSize).SingleLine()
		})
	})
}

// menuIconSize is the size of a kept menu icon at the default UI
// size, the platform menu icon's own.
const menuIconSize = 18

// menuIconKept is whether a menu row shows the icon n beside its words.
func menuIconKept(n IconName) bool {
	return n == IconTrash || n == IconExport
}

// tintedIcon keys an icon drawn in a color of its own.
type tintedIcon struct {
	name IconName
	ink  ui.Color
}

// TintedMenuIcon is the icon as a menu's item shows it in ink, whatever
// the words' color, as a group's icon wears its tint: drawn once for each
// ink and kept. It is nil where it cannot be drawn.
func (n IconName) TintedMenuIcon(ink ui.Color) ui.MenuIcon {
	key := tintedIcon{n, ink}
	if icon, ok := menuIcons.Load(key); ok {
		return icon.(ui.MenuIcon)
	}
	icon, err := mygo.NewMenuIconSVG(inked{n.SVG(), ink}, false)
	if err != nil {
		return nil
	}
	menuIcons.Store(key, ui.MenuIcon(icon))
	return icon
}

// inked draws an SVG as an icon is drawn, its shapes' coverage alone, in
// ink.
type inked struct {
	*ui.SVG
	ink ui.Color
}

func (s inked) Image(w, h int, current color.Color) *image.RGBA {
	img := s.SVG.Image(w, h, current)
	for i := 0; i < len(img.Pix); i += 4 {
		// Premultiplied: the ink at the shapes' coverage, and its own alpha.
		a := uint32(img.Pix[i+3]) * uint32(s.ink.A) / 255
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = uint8(uint32(s.ink.R)*a/255), uint8(uint32(s.ink.G)*a/255), uint8(uint32(s.ink.B)*a/255), uint8(a)
	}
	return img
}
