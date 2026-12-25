// Package icon draws the tray icon: the Vigil mark (or a pending count) on a
// coloured tile. The geometry matches assets/brand/vigil-icon.svg.
package icon

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"
	"strings"
)

var (
	white  = color.RGBA{255, 255, 255, 255}
	orange = color.RGBA{0xF9, 0x73, 0x16, 255}
	amber  = color.RGBA{0xFB, 0xBF, 0x24, 255}
	pale   = color.RGBA{0xFF, 0xF3, 0xC4, 255}
)

// The flame outlines, copied from assets/brand/vigil-icon.svg.
var (
	outerFlame = flatten("M256 312 C196 312 158 272 158 220 C158 180 182 160 192 122 C204 148 214 164 232 172 C214 118 232 74 284 34 C272 86 298 108 322 138 C334 152 342 166 344 184 C358 172 364 154 362 134 C388 164 396 196 390 226 C380 278 326 312 256 312 Z")
	midFlame   = flatten("M256 306 C216 306 190 280 192 244 C194 212 220 200 226 170 C236 196 246 206 260 208 C248 172 260 138 290 112 C286 154 308 172 322 196 C332 214 334 232 330 250 C322 284 294 306 256 306 Z")
	coreFlame  = flatten("M256 302 C232 302 218 286 220 266 C222 244 246 234 252 204 C264 228 292 240 292 268 C292 288 276 302 256 302 Z")
)

type point struct{ x, y float64 }

// flatten turns an SVG path of one M, then C commands, into a polygon.
func flatten(path string) []point {
	var n []float64
	for _, f := range strings.Fields(path) {
		if v, err := strconv.ParseFloat(strings.TrimLeft(f, "MCZ"), 64); err == nil {
			n = append(n, v)
		}
	}
	out := []point{{n[0], n[1]}}
	for i := 2; i+5 < len(n); i += 6 {
		p := out[len(out)-1]
		for step := 1; step <= 12; step++ {
			t := float64(step) / 12
			u := 1 - t
			a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
			out = append(out, point{a*p.x + b*n[i] + c*n[i+2] + d*n[i+4], a*p.y + b*n[i+1] + c*n[i+3] + d*n[i+5]})
		}
	}
	return out
}

func inside(poly []point, x, y float64) bool {
	in := false
	for i, a := range poly {
		b := poly[(i+1)%len(poly)]
		if (a.y > y) != (b.y > y) && x < a.x+(y-a.y)*(b.x-a.x)/(b.y-a.y) {
			in = !in
		}
	}
	return in
}

// Parse reads "#rrggbb"; anything else gives black.
func Parse(hex string) color.RGBA {
	var v [3]uint8
	if len(hex) == 7 {
		for i := range v {
			v[i] = nibble(hex[1+2*i])<<4 | nibble(hex[2+2*i])
		}
	}
	return color.RGBA{v[0], v[1], v[2], 255}
}

func nibble(c byte) uint8 {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	}
	return 0
}

// Mix blends a towards b by t in [0,1].
func Mix(a, b color.RGBA, t float64) color.RGBA {
	m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 255}
}

// 3x5 digits, one row per 3 bits.
var digits = [10][5]uint8{
	{7, 5, 5, 5, 7}, {2, 6, 2, 2, 7}, {7, 1, 7, 4, 7}, {7, 1, 7, 1, 7}, {5, 5, 7, 1, 1},
	{7, 4, 7, 1, 7}, {7, 4, 7, 5, 7}, {7, 1, 1, 1, 1}, {7, 5, 7, 5, 7}, {7, 5, 7, 1, 7},
}

// PNG renders a 32px icon. A positive count replaces the mark with the number.
func PNG(tile color.RGBA, count int) []byte {
	const size, ss = 32, 4
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			var r, g, b, n int
			for sy := range ss {
				for sx := range ss {
					u := (float64(x) + (float64(sx)+0.5)/ss) * 512 / size
					v := (float64(y) + (float64(sy)+0.5)/ss) * 512 / size
					if c, ok := sample(u, v, tile, count); ok {
						r, g, b, n = r+int(c.R), g+int(c.G), b+int(c.B), n+1
					}
				}
			}
			if n > 0 {
				img.SetNRGBA(x, y, color.NRGBA{uint8(r / n), uint8(g / n), uint8(b / n), uint8(n * 255 / (ss * ss))})
			}
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

// sample returns the colour at a point of the 512 unit design grid.
func sample(x, y float64, tile color.RGBA, count int) (color.RGBA, bool) {
	// Rounded square filling almost the whole canvas: tray icons are tiny.
	dx := math.Max(math.Abs(x-256)-144, 0)
	dy := math.Max(math.Abs(y-256)-144, 0)
	if math.Hypot(dx, dy) > 112 {
		return color.RGBA{}, false
	}
	if count > 0 {
		if digit(x, y, min(count, 99)) {
			return white, true
		}
		return tile, true
	}
	if segment(x, y, 122, 274, 256, 434) < 40 || segment(x, y, 256, 434, 390, 274) < 40 {
		return white, true
	}
	switch {
	case inside(coreFlame, x, y):
		return pale, true
	case inside(midFlame, x, y):
		return amber, true
	case inside(outerFlame, x, y):
		return orange, true
	}
	return tile, true
}

func digit(x, y float64, count int) bool {
	shown := []int{count % 10}
	cell := 72.0
	if count >= 10 {
		shown, cell = []int{count / 10, count % 10}, 60
	}
	width := cell * float64(4*len(shown)-1)
	col := int(math.Floor((x - (256 - width/2)) / cell))
	row := int(math.Floor((y - (256 - cell*5/2)) / cell))
	if col < 0 || col >= 4*len(shown)-1 || col%4 == 3 || row < 0 || row > 4 {
		return false
	}
	return digits[shown[col/4]][row]&(4>>(col%4)) != 0
}

func segment(px, py, ax, ay, bx, by float64) float64 {
	vx, vy := bx-ax, by-ay
	t := math.Max(0, math.Min(1, ((px-ax)*vx+(py-ay)*vy)/(vx*vx+vy*vy)))
	return math.Hypot(px-ax-t*vx, py-ay-t*vy)
}
