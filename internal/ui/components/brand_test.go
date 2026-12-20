package components

import (
	"strings"
	"testing"
)

// TestBrandMarkIsAsteraStarTrail pins the cover mark to Adam's star-trail
// a: five layers in trail order (left leg, right leg, bottom return
// loop, comet trail, star), each parsing, in one shared near-square
// frame. The upstream Incipit profile artwork must not come back
// (BRAND.md).
func TestBrandMarkIsAsteraStarTrail(t *testing.T) {
	arts, err := brandArtwork()
	if err != nil {
		t.Fatalf("brand artwork does not parse: %v", err)
	}
	if len(arts) != 5 {
		t.Fatalf("brand mark has %d layers, want 5 trail layers", len(arts))
	}
	wantShapes := []int{1, 1, 2, 1, 1}
	for i, art := range arts {
		if len(art.shapes) != wantShapes[i] {
			t.Errorf("layer %d has %d shapes, want %d", i, len(art.shapes), wantShapes[i])
		}
		if art.w != arts[0].w || art.h != arts[0].h {
			t.Errorf("layer %d frame %.0fx%.0f, want shared %.0fx%.0f", i, art.w, art.h, arts[0].w, arts[0].h)
		}
	}
	if aspect := BrandAspect(); aspect < 0.9 || aspect > 1.05 {
		t.Errorf("brand mark aspect %.3f, want near-square star-trail a", aspect)
	}
}

// TestBrandLayersDrawInTrailOrder pins the animation: a pen draws the
// layers in trail order in one flowing gesture, each stroke beginning
// before the one before it ends so there is no stop-start hitch at
// the joins, the star last and popping as the comet arrives, and the
// whole mark complete at drawn 1 (reduced motion's still). The pen
// front is crisp: no paper-fibre noise from the upstream ink-bleed
// stamp.
func TestBrandLayersDrawInTrailOrder(t *testing.T) {
	for i, layer := range brandLayers {
		if layer.start < 0 || layer.end > 1 || layer.start >= layer.end {
			t.Errorf("layer %d window %.2f-%.2f, want inside 0-1", i, layer.start, layer.end)
		}
		if i > 0 && layer.start < brandLayers[i-1].start {
			t.Errorf("layer %d starts before layer %d", i, i-1)
		}
		if got := layerProgress(0, layer); got != 0 {
			t.Errorf("layer %d progress at 0 is %.2f, want 0", i, got)
		}
		if got := layerProgress(1, layer); got != 1 {
			t.Errorf("layer %d progress at 1 is %.2f, want 1", i, got)
		}
	}
	if !brandLayers[len(brandLayers)-1].pop {
		t.Error("the star, last layer, should pop")
	}
	// Strokes overlap generously: each begins while the one before is
	// still finishing (by at least a fifth of its window), so the pen
	// turns corners without lifting and never waits at a join. The
	// star pops while the comet trail is still arriving.
	for i := 1; i < len(brandLayers); i++ {
		prev := brandLayers[i-1]
		overlap := prev.end - brandLayers[i].start
		if overlap < 0.2*(prev.end-prev.start) {
			t.Errorf("layer %d overlaps layer %d by %.2f, want a flowing handoff", i, i-1, overlap)
		}
	}
	// Eased pen speed, symmetric across a stroke: halfway in time is
	// halfway drawn, and progress never runs backwards.
	layer := brandLayers[0]
	mid := (layer.start + layer.end) / 2
	if got := layerProgress(mid, layer); got < 0.49 || got > 0.51 {
		t.Errorf("pen progress at stroke midpoint is %.2f, want 0.50", got)
	}
	last := float32(0)
	for drawn := float32(0); drawn <= 1; drawn += 0.01 {
		got := layerProgress(drawn, layer)
		if got < last {
			t.Errorf("pen progress runs backwards at drawn %.2f", drawn)
		}
		last = got
	}
	for _, banned := range []string{"noise", "hash", "fibre"} {
		if strings.Contains(penSource, banned) {
			t.Errorf("pen shader contains %q: the front must stay crisp, no ink bleed", banned)
		}
	}
}
