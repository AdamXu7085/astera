package page

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// Bound the texture in physical pixels, independently of display scale. The
// resulting soft prose is only a moving preview; the editor resumes at native
// resolution once settled. Never rerasterize it as the zoom scale changes.
const transitionPixels = 1024

type pageSnapshot struct {
	canvas                     *ui.Canvas
	width, height, layoutWidth float32
	version                    uint64
}

func (el *Element) transitionView(c *ui.Context) {
	el.frameNow = c.Now()
	ui.Box(c).Key("page-transition").Fill().IgnoreInput(true).
		Background(el.Theme.Surface.Page).Draw(func(p *ui.Painter, r ui.Rect) {
		if el.Editor.closed || r.W <= 0 || r.H <= 0 {
			return
		}
		shot := el.snapshot
		if shot == nil || shot.width != r.W || shot.height != r.H || shot.layoutWidth != el.LayoutWidth || shot.version != el.Editor.Engine.Version() {
			scale := min(float32(1), float32(transitionPixels)/max(r.W, r.H))
			w, h := max(1, int(math.Ceil(float64(r.W*scale)))), max(1, int(math.Ceil(float64(r.H*scale))))
			shot = &pageSnapshot{canvas: ui.NewCanvas(w, h), width: r.W, height: r.H, layoutWidth: el.LayoutWidth, version: el.Editor.Engine.Version()}
			// Use the final logical viewport for layout, not the animated
			// visible bounds nor the bitmap's reduced pixel dimensions.
			view := ui.Rect{W: r.W, H: r.H}
			el.builds++ // Invalidate paints retained from the previous live view.
			el.viewport = view
			el.Editor.Due(c.Now())
			pl := el.relayout()
			el.follow(pl, c.Now())
			shot.canvas.Draw(p, func(cp *ui.Painter) {
				cp.Transform(ui.Scaling(scale, scale), 0, 0, func() {
					cp.Fill(view, el.Theme.Surface.Page, 0)
					el.paint(cp, view, false)
					el.paintEdges(cp, view)
				})
			})
			el.snapshot = shot
		}
		p.Image(shot.canvas.Bitmap(), r, ui.FillBox)
	})
}
