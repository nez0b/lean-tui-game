package art

import (
	"math"

	"leanvoyage/internal/tui"
)

// Pixels is a drawing surface twice as fine as the text rows: each cell shows
// two square pixels, one above the other.
type Pixels struct {
	c *tui.Canvas
	W int
	H int
	p []tui.Color
}

// NewPixels covers a window with pixels.
func NewPixels(c *tui.Canvas) *Pixels {
	return &Pixels{c: c, W: c.W(), H: 2 * c.H(), p: make([]tui.Color, c.W()*2*c.H())}
}

// Set paints a pixel; alpha below 1 lets what is behind shine through.
func (p *Pixels) Set(x, y int, col tui.Color, alpha float64) {
	if x < 0 || y < 0 || x >= p.W || y >= p.H || alpha <= 0 {
		return
	}
	i := y*p.W + x
	if alpha < 1 {
		under := p.p[i]
		if under == 0 {
			under = p.c.BG(x, y/2)
		}
		col = tui.Mix(under, col, alpha)
	}
	p.p[i] = col
}

// Flush writes the pixels to the window. Cells without pixels are untouched.
func (p *Pixels) Flush() {
	for y := 0; y < p.H; y += 2 {
		for x := range p.W {
			top, bottom := p.p[y*p.W+x], p.p[(y+1)*p.W+x]
			switch {
			case top != 0 && bottom != 0:
				p.c.Draw(x, y/2, "▀", tui.Style{FG: top, BG: bottom})
			case top != 0:
				p.c.Draw(x, y/2, "▀", tui.FG(top))
			case bottom != 0:
				p.c.Draw(x, y/2, "▄", tui.FG(bottom))
			}
		}
	}
}

// Sky paints the background: a faint nebula and drifting, twinkling stars. It
// only touches empty cells, so call it first or last as convenient.
func Sky(c *tui.Canvas, th *Theme, t float64, seed int) {
	ox, oy := c.Origin()
	for y := range c.H() {
		for x := range c.W() {
			if !c.Blank(x, y) {
				continue
			}
			gx, gy := float64(x+ox), float64(y+oy)*2
			n := fbm(gx/38+float64(seed), gy/38, 3, 3)
			bg := th.BG
			if v := math.Round(clamp((n-0.45)*3.2, 0, 1)*7) / 7; v > 0 {
				which := noise(gx/60, gy/60, float64(seed)+9)
				bg = tui.Mix(bg, tui.Gradient(which, th.Nebula...), 0.55*v)
			}
			c.Draw(x, y, " ", tui.Style{BG: bg})
		}
	}
	for layer := range 3 {
		speed := []float64{0, 0.25, 0.7}[layer]
		density := []float64{0.013, 0.008, 0.004}[layer]
		glyph := []string{"·", "∙", "✦"}[layer]
		shift := int(math.Floor(t * speed))
		for y := range c.H() {
			for x := range c.W() {
				wx, wy := x+ox+shift, y+oy
				if hash(wx, wy, seed*7+layer) >= density || !c.Blank(x, y) {
					continue
				}
				phase := hash(wx, wy, 99) * 2 * math.Pi
				glow := 0.55 + 0.45*math.Sin(t*(0.6+hash(wx, wy, 5))+phase)
				tone := tui.Gradient(hash(wx, wy, 42), th.Dim, th.Text, th.Accent, th.Star)
				c.Draw(x, y, glyph, tui.FG(tui.Mix(c.BG(x, y), tone, (0.35+0.65*glow)*[]float64{0.5, 0.75, 1}[layer])))
			}
		}
	}
}

// biome describes how a planet's surface is coloured.
type biome struct {
	ramp   []uint32 // from low ground to high
	scale  float64
	bands  float64 // stripes for gas giants
	clouds float64
	glow   uint32 // light that shines without the sun
	air    uint32
	rings  bool
}

var biomes = map[string]biome{
	"ocean":    {ramp: []uint32{0x0b2f6b, 0x1557a8, 0x1f7fd1, 0x3fb68b, 0x7bcf6e}, scale: 1.7, clouds: 0.55, air: 0x7cc7ff},
	"desert":   {ramp: []uint32{0x7a4420, 0xb06a32, 0xd99a52, 0xf0c987}, scale: 2.2, bands: 1.2, air: 0xffd9a0},
	"lava":     {ramp: []uint32{0xff5a1f, 0x8a1e12, 0x3a1512, 0x241012, 0x3d1c18}, scale: 2.4, glow: 0xff7a2a, air: 0xff6a3a},
	"ice":      {ramp: []uint32{0x7fb4e0, 0xaed7f2, 0xdaf0fb, 0xffffff}, scale: 2.0, clouds: 0.25, air: 0xc6ecff},
	"gas":      {ramp: []uint32{0xb56a4a, 0xe3a873, 0xf3d9ae, 0xc98a62, 0x9a5a50}, scale: 0.9, bands: 5, air: 0xffe2b8},
	"jungle":   {ramp: []uint32{0x0c4a4a, 0x14724a, 0x2f9e44, 0x7ccf4f, 0xc7e36b}, scale: 2.1, clouds: 0.45, air: 0xa8ffb0},
	"crystal":  {ramp: []uint32{0x4b2a8c, 0x8a4be0, 0xc98bff, 0x7fe9ff, 0xffffff}, scale: 3.4, air: 0xd9b0ff},
	"ringed":   {ramp: []uint32{0x9b7bd0, 0xc3a6ee, 0xe7d6ff, 0xa88ad8}, scale: 0.8, bands: 4, air: 0xe5d0ff, rings: true},
	"storm":    {ramp: []uint32{0x1d2b53, 0x2f4a86, 0x5a7fc0, 0xa9c4ee, 0x3b5a9a}, scale: 1.3, bands: 2.5, clouds: 0.5, air: 0x9fc0ff},
	"moonrock": {ramp: []uint32{0x4c4f5e, 0x73778a, 0x9a9eb0, 0xc6c9d6}, scale: 3.0, air: 0xc0c4d8},
}

// Planet draws a lit, turning sphere of radius r pixels around the pixel
// position cx, cy. dim fades it, for places that are still locked.
func Planet(px *Pixels, cx, cy, r float64, kind string, t float64, seed int, dim float64, bg tui.Color) {
	b, ok := biomes[kind]
	if !ok {
		b = biomes["moonrock"]
	}
	ramp := make([]tui.Color, len(b.ramp))
	for i, v := range b.ramp {
		ramp[i] = tui.Hex(v)
	}
	shade := func(col tui.Color) tui.Color { return tui.Mix(col, bg, dim) }
	ring := func(front bool) {
		if !b.rings {
			return
		}
		for y := int(cy - r); y <= int(cy+r)+1; y++ {
			for x := int(cx - 2.2*r); x <= int(cx+2.2*r)+1; x++ {
				dx, dy := (float64(x)-cx)/r, (float64(y)-cy)/r
				dy2 := (dy - 0.18*dx) / 0.30 // seen at a slant and slightly tilted
				d := math.Hypot(dx, dy2)
				if d < 1.35 || d > 2.1 || (dy2 > 0) != front {
					continue
				}
				a := 0.85
				if math.Abs(d-1.75) < 0.07 {
					a = 0.15 // the gap
				}
				px.Set(x, y, shade(tui.Gradient((d-1.35)/0.75, h(0xf3e6c8), h(0xb79ad6), h(0x7a69a8))), a*(1-0.75*dim))
			}
		}
	}
	ring(false)
	// Light comes from the upper left, in front.
	const lx, ly, lz = -0.55, -0.50, 0.67
	for y := int(cy - r - 2); y <= int(cy+r+2); y++ {
		for x := int(cx - r - 2); x <= int(cx+r+2); x++ {
			dx, dy := (float64(x)-cx)/r, (float64(y)-cy)/r
			d := math.Hypot(dx, dy)
			if d >= 1 {
				if halo := 1 - (d-1)*r/1.6; halo > 0 && r > 4 {
					px.Set(x, y, shade(tui.Hex(b.air)), 0.28*halo*clamp(0.55-0.6*(dx+dy), 0.1, 1)*(1-dim))
				}
				continue
			}
			nz := math.Sqrt(1 - d*d)
			// Turn the surface under the light.
			a := t * 0.25
			sx, sy, sz := dx*math.Cos(a)+nz*math.Sin(a), dy, -dx*math.Sin(a)+nz*math.Cos(a)
			o := float64(seed) * 3.7
			v := fbm(sx*b.scale+o, sy*b.scale+o, sz*b.scale, 4)
			v = clamp((v-0.5)*1.9+0.5, 0, 1)
			if b.bands > 0 {
				v = clamp(0.5+0.5*math.Sin(sy*b.bands*2.6+(v-0.5)*3.2+o), 0, 1)
			}
			col := tui.Gradient(v, ramp...)
			if b.clouds > 0 {
				k := fbm(sx*2.3+o+t*0.03, sy*4.2, sz*2.3+5, 4)
				col = tui.Mix(col, h(0xffffff), clamp((k-0.52)*4, 0, 1)*b.clouds)
			}
			light := clamp(dx*lx+dy*ly+nz*lz, 0, 1)
			lit := tui.Mix(h(0x05060f), col, 0.10+0.95*light)
			lit = tui.Mix(lit, h(0xffffff), math.Pow(light, 18)*0.35)
			if b.glow != 0 && v < 0.28 {
				lit = tui.Mix(lit, tui.Hex(b.glow), 0.75)
			}
			lit = tui.Mix(lit, tui.Hex(b.air), math.Pow(d, 6)*0.45*light)
			px.Set(x, y, shade(lit), clamp((1-d)*r+0.35, 0, 1))
		}
	}
	ring(true)
}

// Dots is a surface of tiny dots, eight to a cell, for galaxies and plots.
type Dots struct {
	c     *tui.Canvas
	W, H  int
	bits  []uint8
	color []tui.Color
	hits  []int
}

// NewDots covers a window with dots.
func NewDots(c *tui.Canvas) *Dots {
	n := c.W() * c.H()
	return &Dots{c: c, W: 2 * c.W(), H: 4 * c.H(), bits: make([]uint8, n), color: make([]tui.Color, n), hits: make([]int, n)}
}

var dotBit = [4][2]uint8{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}

// Set lights a dot. A cell has one colour, the average of its dots.
func (d *Dots) Set(x, y int, col tui.Color) {
	if x < 0 || y < 0 || x >= d.W || y >= d.H {
		return
	}
	i := y/4*(d.W/2) + x/2
	d.bits[i] |= dotBit[y%4][x%2]
	d.hits[i]++
	d.color[i] = tui.Mix(d.color[i], col, 1/float64(d.hits[i]))
}

// Line joins two dots.
func (d *Dots) Line(x0, y0, x1, y1 float64, col tui.Color) {
	n := int(max(math.Abs(x1-x0), math.Abs(y1-y0))) + 1
	for i := 0; i <= n; i++ {
		f := float64(i) / float64(n)
		d.Set(int(math.Round(lerp(x0, x1, f))), int(math.Round(lerp(y0, y1, f))), col)
	}
}

// Flush writes the dots to the window.
func (d *Dots) Flush() {
	w := d.W / 2
	for i, b := range d.bits {
		if b != 0 {
			d.c.Draw(i%w, i/w, string(rune(0x2800+int(b))), tui.FG(d.color[i]))
		}
	}
}

// Galaxy draws a slowly turning spiral that fills the window. The light
// follows logarithmic arms, broken up by dust and dotted with bright stars.
func Galaxy(c *tui.Canvas, palette []tui.Color, t float64, seed int, dim float64, light bool) {
	px := NewPixels(c)
	cx, cy := float64(px.W-1)/2, float64(px.H-1)/2
	reach := min(cx, cy/0.58)
	arms := float64(2 + seed%2)
	tilt := 0.28 * float64(1-2*(seed%2))
	cos, sin := math.Cos(tilt), math.Sin(tilt)
	for y := range px.H {
		for x := range px.W {
			dx, dy := (float64(x)-cx)/reach, (float64(y)-cy)/reach
			u, v := dx*cos+dy*sin, (-dx*sin+dy*cos)/0.5
			r := math.Hypot(u, v)
			if r > 1.05 {
				continue
			}
			a := math.Atan2(v, u) + t*0.06
			wave := 0.5 + 0.5*math.Cos(arms*(a-3.1*math.Log(r+0.09)))
			dust := noise(math.Cos(a)*r*7+float64(seed)*5, math.Sin(a)*r*7, float64(seed))
			arm := math.Pow(wave, 1.8) * (0.55 + 0.75*dust) * math.Pow(clamp(1.05-r, 0, 1), 0.75)
			core := math.Exp(-r * r * 26)
			glow := clamp(arm*0.95+core*1.2+0.10*(1-r), 0, 1)
			if hash(x, y, seed) > 0.965 && wave > 0.45 && r > 0.15 {
				glow = clamp(glow+0.35+0.25*math.Sin(t*2+hash(x, y, 8)*6), 0, 1)
			}
			col := tui.Gradient(r*1.25-core*0.4, palette...)
			if light && core > 0.3 {
				col = palette[0]
			}
			px.Set(x, y, col, glow*(1-dim))
		}
	}
	px.Flush()
}

// Burst throws sparks outwards from the middle of the window, for a success.
// age is in seconds; after about three seconds nothing is left.
func Burst(c *tui.Canvas, th *Theme, age float64, seed int) {
	if age < 0 || age > 3.2 {
		return
	}
	glyphs := []string{"✦", "★", "·", "∙", "+", "✧"}
	cols := []tui.Color{th.Star, th.Accent, th.Accent2, th.Good, th.Goal}
	for i := range 90 {
		a := hash(i, seed, 1) * 2 * math.Pi
		v := 10 + 30*hash(i, seed, 2)
		x := float64(c.W())/2 + math.Cos(a)*v*(1-math.Exp(-1.6*age))*1.6
		y := float64(c.H())/2 + (math.Sin(a)*v*(1-math.Exp(-1.6*age))+3.5*age*age)*0.6
		life := 1.4 + 1.6*hash(i, seed, 3)
		if xi, yi := int(x), int(y); age < life && c.Blank(xi, yi) && c.Blank(xi-1, yi) && c.Blank(xi+1, yi) {
			c.Draw(xi, yi, glyphs[i%len(glyphs)], tui.FG(tui.Mix(cols[i%len(cols)], c.BG(xi, yi), age/life)))
		}
	}
}
