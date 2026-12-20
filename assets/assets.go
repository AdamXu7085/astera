// Package assets holds the brand artwork the app draws itself: Astera's
// star-trail a, as its vector layers.
package assets

import _ "embed"

// The star-trail a in its five layers, in the order the star drew them:
// left leg, right leg, bottom return loop, comet trail, star. Derived
// from Adam's AppIcon-2 export (the application icon's layers), cropped
// to one shared frame; filled paths only, so each layer takes its own
// ink. They replace the upstream Incipit profile artwork, which
// BRAND.md does not license for modified distributions.
//
//go:embed astera-left-leg.svg
var LeftLeg []byte

//go:embed astera-right-leg.svg
var RightLeg []byte

//go:embed astera-bottom-loop.svg
var BottomLoop []byte

//go:embed astera-comet-trail.svg
var CometTrail []byte

//go:embed astera-star.svg
var Star []byte

// Layers is the mark's layers in trail order.
var Layers = [][]byte{LeftLeg, RightLeg, BottomLoop, CometTrail, Star}
