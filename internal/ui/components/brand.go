package components

import (
	_ "embed"
	"encoding/xml"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/caelyreth/incipit/assets"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// The brand mark is Astera's star-trail a, drawn from its own vector
// layers (assets.Layers, the application icon's layers in trail order)
// rather than a picture of it, so it is crisp at any size. Each layer's
// shapes are filled once into a kept canvas at about the pixels it is
// shown at, rather than as paths each frame, which would cost their
// curves every frame; each frame draws one quad per layer, revealed
// behind the pen shader's crisp front, so a pen draws the a again:
// left leg, right leg, bottom return loop, comet trail, and the star
// itself last.

// brandShape is one filled path of a layer: its data and its fill rule.
type brandShape struct {
	data    string
	evenOdd bool
}

var brandArtwork = sync.OnceValues(func() ([]brandArt, error) {
	arts := make([]brandArt, 0, len(assets.Layers))
	for _, layer := range assets.Layers {
		art, err := parseBrand(layer)
		if err != nil {
			return nil, err
		}
		arts = append(arts, art)
	}
	return arts, nil
})

type brandArt struct {
	w, h   float32
	shapes []brandShape
}

// brandLayer is one stroke of the trail as the pen draws it: the share
// of the whole drawing it takes (start to end, of Paint's drawn), the
// direction the pen travels and a point on its path, and its ink,
// deepening from inkA to inkB along the way. The shares are sized to
// each stroke's length and overlap generously — the next stroke starts
// while the one before is still finishing, as a pen turns a corner
// without lifting — so the drawing flows as one gesture, never
// stopping dead between strokes. The bottom loop is the orbit's far
// side, so it stays pale and faint; the comet trail is the newest
// ink, the most saturated; the star pops as the comet reaches it.
type brandLayer struct {
	start, end     float32
	axisX, axisY   float32
	centreX        float32
	centreY        float32
	inkA, inkB     ui.Color
	alpha          float32
	pop            bool
}

var brandLayers = []brandLayer{
	// Left leg: the oldest ink, pale periwinkle, drawn upward.
	{start: 0, end: 0.34, axisX: 0.24, axisY: -0.97, centreX: 0.38, centreY: 0.50, inkA: ui.RGB(165, 180, 252), inkB: ui.RGB(139, 156, 240), alpha: 1},
	// Right leg: down the far side, deepening to sky, begun while the
	// left leg is still rising into the peak.
	{start: 0.24, end: 0.50, axisX: 0.45, axisY: 0.89, centreX: 0.61, centreY: 0.40, inkA: ui.RGB(118, 162, 247), inkB: ui.RGB(56, 189, 248), alpha: 1},
	// Bottom return loop: the far side of the orbit, pale and faint,
	// returning right to left behind the legs.
	{start: 0.42, end: 0.64, axisX: -1, axisY: 0.08, centreX: 0.50, centreY: 0.68, inkA: ui.RGB(199, 210, 254), inkB: ui.RGB(224, 231, 255), alpha: 0.75},
	// Comet trail: the newest ink, the most saturated, sweeping up
	// to the star.
	{start: 0.56, end: 0.90, axisX: 0.94, axisY: -0.34, centreX: 0.52, centreY: 0.46, inkA: ui.RGB(2, 132, 199), inkB: ui.RGB(34, 211, 238), alpha: 1},
	// The star: brightest, popping while the comet is still arriving,
	// so its light meets the trail rather than waiting for it.
	{start: 0.82, end: 1, axisX: 0.94, axisY: -0.34, centreX: starCentreX, centreY: starCentreY, inkA: ui.RGB(103, 232, 249), inkB: ui.RGB(56, 189, 248), alpha: 1, pop: true},
}

// brandPaintOrder is the layers back to front: the return loop passes
// behind the legs, the comet trail crosses over them, the star last.
var brandPaintOrder = []int{2, 0, 1, 3, 4}

// starCentre is the star's centre in the mark's frame, as a share of
// its width and height, which its pop grows around.
const (
	starCentreX = 0.848
	starCentreY = 0.177
)

//go:embed pen.kage
var penSource string

// pen is the shader a layer is drawn with, and its uniforms.
var pen = sync.OnceValue(func() *penShader {
	s := shader.MustCompile(penSource)
	return &penShader{
		s: s, ink: s.Uniform("Ink"), ink2: s.Uniform("Ink2"),
		drawn: s.Uniform("Drawn"), axisX: s.Uniform("AxisX"),
		axisY: s.Uniform("AxisY"), centreX: s.Uniform("CentreX"),
		centreY: s.Uniform("CentreY"), alpha: s.Uniform("Alpha"),
	}
})

type penShader struct {
	s                              *shader.Shader
	ink, ink2, drawn               shader.Uniform
	axisX, axisY, centreX, centreY shader.Uniform
	alpha                          shader.Uniform
}

// BrandAspect is the mark's width over its height.
func BrandAspect() float32 {
	arts, err := brandArtwork()
	if err != nil || len(arts) == 0 || arts[0].h == 0 {
		return 1
	}
	return arts[0].w / arts[0].h
}

// BrandMark is the mark as a view keeps it: a canvas per layer, its
// shapes filled in at a pixel width stepped up from the one shown
// (brandStep), so the pen scales it a little down between steps and
// a window being resized fills it again only as it crosses a step.
type BrandMark struct {
	canvases [5]*ui.Canvas
	w        int
}

// brandStep is the pixel widths the mark's canvases are filled at:
// multiples of it.
const brandStep = 64

// Paint draws the mark centered in box. drawn, from 0 to 1, is how far
// the pen has drawn it: each layer is drawn along its own direction
// in its turn, and 1 is the mark as the icon has it. The layers carry
// the icon's own inks, deepening toward the star, so ink is the
// caller's ground-side colour and no longer tints the mark.
func (b *BrandMark) Paint(p *ui.Painter, box ui.Rect, ink ui.Color, drawn float32) {
	arts, err := brandArtwork()
	if err != nil || len(arts) != len(brandLayers) || box.W <= 0 || box.H <= 0 || drawn <= 0 {
		return
	}
	art := arts[0]
	s := min(box.W/art.w, box.H/art.h)
	at := ui.Rect{X: box.X + (box.W-art.w*s)/2, Y: box.Y + (box.H-art.h*s)/2, W: art.w * s, H: art.h * s}
	w := brandStep * max(1, int(math.Ceil(float64(at.W*p.Scale())/brandStep)))
	if b.w != w {
		for i, layer := range arts {
			b.canvases[i] = fillBrandLayer(p, layer, w)
		}
		b.w = w
	}
	pn := pen()
	for _, i := range brandPaintOrder {
		layer := brandLayers[i]
		progress := layerProgress(drawn, layer)
		if progress <= 0 {
			continue
		}
		rect := at
		alpha := layer.alpha
		if layer.pop {
			// The star is not drawn stroke by stroke: it pops whole,
			// fading in as it grows around its centre.
			rect = popRect(at, progress)
			progress = 1
			alpha *= min(1, layerProgress(drawn, layer)*1.5)
		}
		v := pn.s.NewValues()
		v.Color(pn.ink, layer.inkA)
		v.Color(pn.ink2, layer.inkB)
		v.Float(pn.drawn, progress)
		v.Float(pn.axisX, layer.axisX)
		v.Float(pn.axisY, layer.axisY)
		v.Float(pn.centreX, layer.centreX)
		v.Float(pn.centreY, layer.centreY)
		v.Float(pn.alpha, alpha)
		pn.s.Draw(p, rect, shader.Options{Values: v, Images: [4]*ui.Bitmap{b.canvases[i].Bitmap()}})
	}
}

// layerProgress is how far a layer has drawn itself when the whole
// mark is drawn to drawn: nothing before its turn, then the pen
// travels across its share easing gently in and out — but never to a
// standstill, since the next stroke is already under way — so the
// joins between strokes have no stop-start hitch.
func layerProgress(drawn float32, layer brandLayer) float32 {
	if drawn <= layer.start {
		return 0
	}
	if drawn >= layer.end {
		return 1
	}
	t := (drawn - layer.start) / (layer.end - layer.start)
	// A blend of linear and smoothstep: the pen keeps a third of its
	// speed through the ends of the stroke and gathers a little in
	// the middle, like a hand turning a corner.
	return 0.35*t + 0.65*t*t*(3-2*t)
}

// popRect is the mark's rect scaled for the star's arrival: the star
// grows around its own centre with a small overshoot, settling at
// the mark as drawn.
func popRect(at ui.Rect, progress float32) ui.Rect {
	// Ease-out-back: past 1 a little, then home.
	const back = 1.70158
	k := progress - 1
	scale := 0.55 + 0.45*(1+(back+1)*k*k*k+back*k*k)
	cx, cy := at.X+starCentreX*at.W, at.Y+starCentreY*at.H
	w, h := at.W*scale, at.H*scale
	return ui.Rect{X: cx - starCentreX*w, Y: cy - starCentreY*h, W: w, H: h}
}

// fillBrandLayer fills a layer's shapes, in white, into a canvas w
// pixels across, read at its pixels from its corner, with no
// transform, so the mask lies on its pixel grid; the pen inks it.
func fillBrandLayer(p *ui.Painter, art brandArt, w int) *ui.Canvas {
	k := float32(w) / art.w
	h := max(1, int(math.Ceil(float64(art.h*k))))
	canvas := ui.NewCanvas(w, h)
	canvas.Draw(p, func(cp *ui.Painter) {
		for _, shape := range art.shapes {
			var path ui.Path
			if walkPathData(shape.data, k, uiPath{&path}) != nil {
				continue
			}
			if shape.evenOdd {
				path.FillRule(ui.EvenOdd)
			}
			cp.FillPath(&path, ui.RGB(255, 255, 255))
		}
	})
	return canvas
}

// parseBrand reads the mark's SVG: its view box and its paths, which use
// absolute moves, lines and cubic curves alone.
func parseBrand(data []byte) (brandArt, error) {
	var doc struct {
		Width  string `xml:"width,attr"`
		Height string `xml:"height,attr"`
		Paths  []struct {
			D        string `xml:"d,attr"`
			FillRule string `xml:"fill-rule,attr"`
		} `xml:"path"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		return brandArt{}, err
	}
	w, err1 := strconv.ParseFloat(doc.Width, 32)
	h, err2 := strconv.ParseFloat(doc.Height, 32)
	if err1 != nil || err2 != nil {
		return brandArt{}, fmt.Errorf("brand: size %q×%q", doc.Width, doc.Height)
	}
	art := brandArt{w: float32(w), h: float32(h)}
	for _, el := range doc.Paths {
		if _, err := ParsePathData(el.D); err != nil {
			return brandArt{}, err
		}
		art.shapes = append(art.shapes, brandShape{data: el.D, evenOdd: el.FillRule == "evenodd"})
	}
	return art, nil
}

// ParsePathData reads an SVG path's data, of moves, lines, horizontal and
// vertical lines, cubic curves and closes, absolute or relative.
func ParsePathData(d string) (*ui.Path, error) {
	var path ui.Path
	err := walkPathData(d, 1, uiPath{&path})
	return &path, err
}

// pathSink takes the segments of path data as walkPathData reads them.
type pathSink interface {
	MoveTo(x, y float32)
	LineTo(x, y float32)
	CubeTo(c1x, c1y, c2x, c2y, x, y float32)
	Close()
}

// uiPath is a ui.Path as a pathSink.
type uiPath struct{ p *ui.Path }

func (u uiPath) MoveTo(x, y float32)             { u.p.MoveTo(x, y) }
func (u uiPath) LineTo(x, y float32)             { u.p.LineTo(x, y) }
func (u uiPath) CubeTo(a, b, c, d, x, y float32) { u.p.CubeTo(a, b, c, d, x, y) }
func (u uiPath) Close()                          { u.p.Close() }

// walkPathData reads path data d into path, every coordinate scaled by k.
func walkPathData(d string, k float32, path pathSink) error {
	nums, cmd := []float32{}, byte(0)
	var cx, cy, sx, sy float32
	flush := func() error {
		need := map[byte]int{'M': 2, 'L': 2, 'H': 1, 'V': 1, 'C': 6, 'Z': 0}
		upper := cmd &^ 0x20
		n, ok := need[upper]
		if !ok {
			return fmt.Errorf("path: command %q", cmd)
		}
		if n == 0 {
			path.Close()
			cx, cy = sx, sy
			return nil
		}
		if len(nums) == 0 || len(nums)%n != 0 {
			return fmt.Errorf("path: %d numbers for %q", len(nums), cmd)
		}
		rel := cmd != upper
		for i := 0; i < len(nums); i += n {
			v := nums[i : i+n]
			ox, oy := float32(0), float32(0)
			if rel {
				ox, oy = cx, cy
			}
			switch upper {
			case 'M':
				cx, cy = v[0]+ox, v[1]+oy
				if i == 0 {
					path.MoveTo(cx, cy)
					sx, sy = cx, cy
				} else {
					path.LineTo(cx, cy)
				}
			case 'L':
				cx, cy = v[0]+ox, v[1]+oy
				path.LineTo(cx, cy)
			case 'H':
				cx = v[0] + ox
				path.LineTo(cx, cy)
			case 'V':
				cy = v[0] + oy
				path.LineTo(cx, cy)
			case 'C':
				path.CubeTo(v[0]+ox, v[1]+oy, v[2]+ox, v[3]+oy, v[4]+ox, v[5]+oy)
				cx, cy = v[4]+ox, v[5]+oy
			}
		}
		return nil
	}
	i := 0
	for i < len(d) {
		ch := d[i]
		switch {
		case ch == ' ' || ch == ',' || ch == '\n' || ch == '\t' || ch == '\r':
			i++
		case pathCommand(ch):
			if cmd != 0 {
				if err := flush(); err != nil {
					return err
				}
			}
			cmd, nums = ch, nums[:0]
			i++
		default:
			j := i + 1
			for j < len(d) && (d[j] >= '0' && d[j] <= '9' || d[j] == '.' || d[j] == 'e' || d[j] == 'E' ||
				(d[j] == '-' && (d[j-1] == 'e' || d[j-1] == 'E'))) {
				// A second point starts a new number, as "1.5.5".
				if d[j] == '.' && strings.IndexByte(d[i:j], '.') >= 0 {
					break
				}
				j++
			}
			v, err := strconv.ParseFloat(d[i:j], 32)
			if err != nil {
				return fmt.Errorf("path: number %q", d[i:j])
			}
			nums = append(nums, float32(v)*k)
			i = j
		}
	}
	if cmd != 0 {
		return flush()
	}
	return nil
}

// pathCommand is whether ch is a command of the path data ParsePathData
// reads.
func pathCommand(ch byte) bool {
	switch ch &^ 0x20 {
	case 'M', 'L', 'H', 'V', 'C', 'Z':
		return true
	}
	return false
}
