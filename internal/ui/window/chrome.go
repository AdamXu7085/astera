package window

import (
	"strings"

	"github.com/caelyreth/incipit/internal/app/workspace"
	"github.com/caelyreth/incipit/internal/editor/doc"
	"github.com/caelyreth/incipit/internal/editor/policies/find"
	"github.com/caelyreth/incipit/internal/editor/policies/outline"
	"github.com/caelyreth/incipit/internal/editor/policies/statistics"
	"github.com/caelyreth/incipit/internal/ui/components"
	"github.com/caelyreth/incipit/internal/ui/page"
	"github.com/caelyreth/incipit/internal/ui/shell"
	"github.com/caelyreth/incipit/locales"
)

// chromeKey identifies the editor state the footer and formatting toolbar
// show. Recomputing only when it changes keeps the counts off the frame
// path and the previews out of every redraw.
type chromeKey struct {
	page   workspace.PageID
	snap   *doc.Snapshot
	sel    doc.Selection
	active bool
	// find is the find's mode on the page, which its count follows.
	find any
	// stats is which counts the footer shows, as Settings chose.
	stats statVisibility
}

// statVisibility is which of the footer's counts are shown.
type statVisibility struct {
	words, characters, cjk bool
}

// refreshEditorChrome updates the statistics and formatting state from
// the active page. It is safe to call before the page's editor exists: the
// page itself then draws no editor and the chrome stays quiet.
func (a *AppState) refreshEditorChrome() {
	if a == nil || a.Shell == nil || a.Workspace == nil {
		return
	}
	_, id, ok := a.activeSession()
	el := a.frontEditor()
	if !ok || el == nil {
		a.chrome = chromeKey{}
		a.Shell.Statistics = ""
		a.Shell.Outline = nil
		a.Shell.OutlineCurrent = 0
		a.Shell.FindCount = shell.FindCount{}
		a.refreshToolbarState()
		return
	}
	ed := el.Editor
	view, _ := ed.Engine.View(ed.View)
	prev := a.chrome
	key := chromeKey{page: id, snap: ed.Engine.Snapshot(), sel: view.Selection, active: true, find: view.Modes.Of(find.ID), stats: a.statVisibility()}
	if key != prev {
		a.chrome = key
		a.Shell.Statistics = pageStatistics(ed, key.stats)
		a.Shell.FindCount = findCount(ed)
		if key.page != prev.page || key.snap != prev.snap {
			a.refreshOutline(ed)
		}
		a.refreshToolbarState()
	}
	if len(a.Shell.Outline) > 0 {
		a.Shell.OutlineCurrent = a.activeOutline(el)
	}
}

// activeSession is the session of the page in front, whether or not its
// editor has been opened yet.
func (a *AppState) activeSession() (*sheetSession, workspace.PageID, bool) {
	if a == nil || a.Workspace == nil {
		return nil, 0, false
	}
	id, ok := a.Workspace.Active()
	if !ok {
		return nil, 0, false
	}
	session, ok := a.sessions[id]
	return session, id, ok && session != nil
}

// statVisibility is which counts Settings shows in the footer. The
// master switch off shows none, whatever the counts say, so turning it
// back on restores the counts as they were left.
func (a *AppState) statVisibility() statVisibility {
	if !a.optionOn("statistics.enabled") {
		return statVisibility{}
	}
	return statVisibility{
		words:      a.optionOn("statistics.words"),
		characters: a.optionOn("statistics.characters"),
		cjk:        a.optionOn("statistics.cjk"),
	}
}

// pageStatistics counts the page and, when there is one, what the
// selection covers. The page count uses the statistics policy's summary.
func pageStatistics(ed *page.Editor, show statVisibility) string {
	snap := ed.Engine.Snapshot()
	page := statistics.Page(ed.Engine.Store(), snap.Root())
	sel := ed.Selection()
	var selection *statistics.Counts
	if sel.Kind == doc.SelectNode || sel.Kind == doc.SelectText && !sel.IsCollapsed() {
		_, text := ed.Engine.Copy(ed.View)
		counts := statistics.CountText(text)
		selection = &counts
	}
	return formatStatistics(page, selection, show)
}

// formatStatistics is the footer's spelling of the counts Settings
// shows, in the language the app shows. A selection is shown against the
// page's totals; nil means nothing is selected. No count shown spells
// nothing, and the footer stays quiet.
func formatStatistics(page statistics.Counts, selection *statistics.Counts, show statVisibility) string {
	var parts []string
	if selection == nil {
		if show.words {
			parts = append(parts, locales.StatWords(page.Words))
		}
		if show.characters {
			parts = append(parts, locales.StatCharacters(page.Characters))
		}
		if show.cjk && page.CJK > 0 {
			parts = append(parts, locales.StatCJK(components.Thousands(page.CJK)))
		}
		return strings.Join(parts, "  ·  ")
	}
	if show.words {
		parts = append(parts, locales.StatOf(locales.StatWords(selection.Words), locales.StatWords(page.Words)))
	}
	if show.characters {
		parts = append(parts, locales.StatOf(locales.StatCharacters(selection.Characters), locales.StatCharacters(page.Characters)))
	}
	if show.cjk && (page.CJK > 0 || selection.CJK > 0) {
		parts = append(parts, locales.StatCJKOf(components.Thousands(selection.CJK), components.Thousands(page.CJK)))
	}
	return strings.Join(parts, "  ·  ")
}

func (a *AppState) refreshOutline(ed *page.Editor) {
	headings := outline.Page(ed.Engine.Store(), ed.Engine.Snapshot().Root())
	if len(headings) == 0 {
		a.Shell.Outline = nil
		a.Shell.OutlineCurrent = 0
		return
	}
	items := make([]shell.OutlineItem, len(headings))
	for i, h := range headings {
		items[i] = shell.OutlineItem{Node: uint64(h.Node), Level: h.Level, Title: h.Title}
	}
	a.Shell.Outline = items
}

func (a *AppState) activeOutline(el *page.Element) int {
	return el.ActiveUnit(len(a.Shell.Outline), func(i int) doc.ID {
		return doc.ID(a.Shell.Outline[i].Node)
	})
}
