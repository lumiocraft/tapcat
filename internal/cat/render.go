// Package cat contains the platform independent part of Lumio TapCat:
// the animation state machine and the vector renderer for the cat.
package cat

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/vector"
)

// Base canvas size in "design units". The real pixel size is units * scale.
const (
	BaseW = 220
	BaseH = 190
)

// Lumio palette.
var (
	cOutline = color.RGBA{0x45, 0x3b, 0x31, 0xff}
	cFur     = color.RGBA{0xff, 0xf1, 0xdc, 0xff}
	cOrange  = color.RGBA{0xff, 0xb2, 0x70, 0xff}
	cStripe  = color.RGBA{0xf2, 0x93, 0x4c, 0xff}
	cPink    = color.RGBA{0xff, 0xb3, 0xc7, 0xff}
	cNose    = color.RGBA{0xff, 0x8f, 0xa3, 0xff}
	cEye     = color.RGBA{0x3a, 0x2f, 0x2a, 0xff}
	cWhite   = color.RGBA{0xff, 0xff, 0xff, 0xff}
	cKbBody  = color.RGBA{0xe0, 0x78, 0x56, 0xff}
	cKbDark  = color.RGBA{0xb3, 0x55, 0x2f, 0xff}
	cKey     = color.RGBA{0xf5, 0xf1, 0xe8, 0xff}
	cKeyLit  = color.RGBA{0xff, 0xc9, 0x4d, 0xff}
	cHeart   = color.RGBA{0xff, 0x6b, 0x9a, 0xff}
	cZ       = color.RGBA{0xe0, 0x78, 0x56, 0xff}
)

// Mood selects the facial expression.
type Mood int

const (
	MoodNormal Mood = iota
	MoodHappy
	MoodSurprised
	MoodAsleep
)

// Floaty is a particle (heart or Z) that drifts upwards.
type Floaty struct {
	X, Y  float64 // design units
	Age   float64 // seconds
	Life  float64 // seconds
	Scale float64
}

// Pose is everything the renderer needs to draw one frame.
type Pose struct {
	PawL, PawR float64 // 0 up .. 1 pressed
	KeyL, KeyR int     // lit key index under each paw, -1 for none
	KeyLLit    float64
	KeyRLit    float64
	Tail       float64 // sway, -1..1
	Blink      float64 // 0 open .. 1 closed
	Mood       Mood
	Bob        float64 // head nod, 0..1
	Lean       float64 // head lean, -1..1
	Hearts     []Floaty
	Zs         []Floaty
}

// Keyboard layout (design units).
const (
	kbRows = 3
	kbCols = 10
)

func keyRect(i int) (x, y, w, h float64) {
	r, c := i/kbCols, i%kbCols
	return 36 + float64(c)*15, 151 + float64(r)*11, 13, 9
}

// Renderer draws poses into a reusable RGBA buffer (premultiplied alpha).
type Renderer struct {
	Scale float64
	W, H  int
	img   *image.RGBA
	rz    *vector.Rasterizer
}

// NewRenderer creates a renderer for the given scale (1.0 = 220x190 px).
func NewRenderer(scale float64) *Renderer {
	if scale < 0.3 {
		scale = 0.3
	}
	w := int(math.Round(BaseW * scale))
	h := int(math.Round(BaseH * scale))
	return &Renderer{Scale: scale, W: w, H: h, img: image.NewRGBA(image.Rect(0, 0, w, h)), rz: vector.NewRasterizer(w, h)}
}

// path records one shape in design units; fill rasterises it inside its own
// small bounding box so a frame costs a fraction of a full-canvas pass.
type path struct {
	r          *Renderer
	ops        []op
	minX, minY float32
	maxX, maxY float32
}

type op struct {
	kind int // 0 move, 1 line, 2 quad, 3 cube, 4 close
	v    [6]float32
}

func (r *Renderer) begin() *path {
	return &path{r: r, ops: make([]op, 0, 12), minX: 1e9, minY: 1e9, maxX: -1e9, maxY: -1e9}
}

func (p *path) pt(x, y float64) (float32, float32) {
	fx, fy := float32(x*p.r.Scale), float32(y*p.r.Scale)
	if fx < p.minX {
		p.minX = fx
	}
	if fy < p.minY {
		p.minY = fy
	}
	if fx > p.maxX {
		p.maxX = fx
	}
	if fy > p.maxY {
		p.maxY = fy
	}
	return fx, fy
}
func (p *path) move(x, y float64) {
	a, b := p.pt(x, y)
	p.ops = append(p.ops, op{0, [6]float32{a, b}})
}
func (p *path) line(x, y float64) {
	a, b := p.pt(x, y)
	p.ops = append(p.ops, op{1, [6]float32{a, b}})
}
func (p *path) quad(cx, cy, x, y float64) {
	a, b := p.pt(cx, cy)
	c, d := p.pt(x, y)
	p.ops = append(p.ops, op{2, [6]float32{a, b, c, d}})
}
func (p *path) cube(ax, ay, bx, by, x, y float64) {
	a, b := p.pt(ax, ay)
	c, d := p.pt(bx, by)
	e, f := p.pt(x, y)
	p.ops = append(p.ops, op{3, [6]float32{a, b, c, d, e, f}})
}
func (p *path) close() { p.ops = append(p.ops, op{4, [6]float32{}}) }

func (p *path) fill(c color.RGBA) {
	r := p.r
	b := image.Rect(int(math.Floor(float64(p.minX)))-1, int(math.Floor(float64(p.minY)))-1,
		int(math.Ceil(float64(p.maxX)))+1, int(math.Ceil(float64(p.maxY)))+1).Intersect(r.img.Bounds())
	if b.Empty() {
		return
	}
	ox, oy := float32(b.Min.X), float32(b.Min.Y)
	r.rz.Reset(b.Dx(), b.Dy())
	for _, o := range p.ops {
		v := o.v
		switch o.kind {
		case 0:
			r.rz.MoveTo(v[0]-ox, v[1]-oy)
		case 1:
			r.rz.LineTo(v[0]-ox, v[1]-oy)
		case 2:
			r.rz.QuadTo(v[0]-ox, v[1]-oy, v[2]-ox, v[3]-oy)
		case 3:
			r.rz.CubeTo(v[0]-ox, v[1]-oy, v[2]-ox, v[3]-oy, v[4]-ox, v[5]-oy)
		case 4:
			r.rz.ClosePath()
		}
	}
	r.rz.Draw(r.img, b, image.NewUniform(c), image.Point{})
}

const kappa = 0.5522847498

func (r *Renderer) ellipse(cx, cy, rx, ry float64, c color.RGBA) {
	p := r.begin()
	p.move(cx+rx, cy)
	p.cube(cx+rx, cy+ry*kappa, cx+rx*kappa, cy+ry, cx, cy+ry)
	p.cube(cx-rx*kappa, cy+ry, cx-rx, cy+ry*kappa, cx-rx, cy)
	p.cube(cx-rx, cy-ry*kappa, cx-rx*kappa, cy-ry, cx, cy-ry)
	p.cube(cx+rx*kappa, cy-ry, cx+rx, cy-ry*kappa, cx+rx, cy)
	p.close()
	p.fill(c)
}

// outlined draws a shape twice: slightly bigger in outline colour, then in fill.
func (r *Renderer) outlinedEllipse(cx, cy, rx, ry, o float64, c color.RGBA) {
	r.ellipse(cx, cy, rx+o, ry+o, cOutline)
	r.ellipse(cx, cy, rx, ry, c)
}

func (r *Renderer) poly(pts [][2]float64, c color.RGBA) {
	p := r.begin()
	for i, q := range pts {
		if i == 0 {
			p.move(q[0], q[1])
		} else {
			p.line(q[0], q[1])
		}
	}
	p.close()
	p.fill(c)
}

func (r *Renderer) roundRect(x, y, w, h, rad float64, c color.RGBA) {
	p := r.begin()
	k := rad * (1 - kappa)
	p.move(x+rad, y)
	p.line(x+w-rad, y)
	p.cube(x+w-k, y, x+w, y+k, x+w, y+rad)
	p.line(x+w, y+h-rad)
	p.cube(x+w, y+h-k, x+w-k, y+h, x+w-rad, y+h)
	p.line(x+rad, y+h)
	p.cube(x+k, y+h, x, y+h-k, x, y+h-rad)
	p.line(x, y+rad)
	p.cube(x, y+k, x+k, y, x+rad, y)
	p.close()
	p.fill(c)
}

// capsule draws a thick line with round caps.
func (r *Renderer) capsule(x1, y1, x2, y2, w float64, c color.RGBA) {
	dx, dy := x2-x1, y2-y1
	l := math.Hypot(dx, dy)
	if l < 1e-6 {
		r.ellipse(x1, y1, w/2, w/2, c)
		return
	}
	nx, ny := -dy/l*w/2, dx/l*w/2
	r.poly([][2]float64{{x1 + nx, y1 + ny}, {x2 + nx, y2 + ny}, {x2 - nx, y2 - ny}, {x1 - nx, y1 - ny}}, c)
	r.ellipse(x1, y1, w/2, w/2, c)
	r.ellipse(x2, y2, w/2, w/2, c)
}

func (r *Renderer) polyline(pts [][2]float64, w float64, c color.RGBA) {
	for i := 1; i < len(pts); i++ {
		r.capsule(pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1], w, c)
	}
}

func quadPts(x0, y0, cx, cy, x1, y1 float64, n int) [][2]float64 {
	out := make([][2]float64, 0, n+1)
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		a, b, c := (1-t)*(1-t), 2*(1-t)*t, t*t
		out = append(out, [2]float64{a*x0 + b*cx + c*x1, a*y0 + b*cy + c*y1})
	}
	return out
}

func withAlpha(c color.RGBA, a float64) color.RGBA {
	if a < 0 {
		a = 0
	}
	if a > 1 {
		a = 1
	}
	return color.RGBA{uint8(float64(c.R) * a), uint8(float64(c.G) * a), uint8(float64(c.B) * a), uint8(255 * a)}
}

func (r *Renderer) heart(cx, cy, s float64, c color.RGBA) {
	r.ellipse(cx-s*0.5, cy-s*0.25, s*0.55, s*0.55, c)
	r.ellipse(cx+s*0.5, cy-s*0.25, s*0.55, s*0.55, c)
	r.poly([][2]float64{{cx - s*1.0, cy - s*0.05}, {cx + s*1.0, cy - s*0.05}, {cx, cy + s*1.15}}, c)
}

// letterZ draws a small "Z".
func (r *Renderer) letterZ(cx, cy, s float64, c color.RGBA) {
	r.polyline([][2]float64{{cx - s, cy - s}, {cx + s, cy - s}, {cx - s, cy + s}, {cx + s, cy + s}}, math.Max(1.8, s*0.45), c)
}

// Render draws pose p and returns the (reused) image. The image is
// premultiplied RGBA with a transparent background.
func (r *Renderer) Render(p Pose) *image.RGBA {
	draw.Draw(r.img, r.img.Bounds(), image.Transparent, image.Point{}, draw.Src)

	asleep := p.Mood == MoodAsleep
	headDY := 3*p.Bob + 0.0
	if asleep {
		headDY += 7
	}
	headDX := 3 * p.Lean
	hx, hy := 110+headDX, 84+headDY

	// Tail (behind everything). Sways from behind the keyboard on the right.
	sway := p.Tail
	tail := quadPts(168, 160, 205+sway*8, 118, 190+sway*22, 70+math.Abs(sway)*-4, 18)
	r.polyline(tail, 17, cOutline)
	r.polyline(tail, 11, cFur)
	r.polyline(tail[12:], 11, cOrange)
	r.ellipse(tail[len(tail)-1][0], tail[len(tail)-1][1], 5.5, 5.5, cOrange)

	// Body.
	r.outlinedEllipse(110, 130, 54, 44, 3, cFur)

	// Ears.
	earWob := 0.0
	if p.Mood == MoodSurprised {
		earWob = -4
	}
	for _, side := range []float64{-1, 1} {
		ex := hx + side*34
		r.poly([][2]float64{{ex - side*17, hy - 21}, {hx + side*49, hy - 66 + earWob}, {ex + side*17, hy - 35}}, cOutline)
		r.poly([][2]float64{{ex - side*13, hy - 24}, {hx + side*45, hy - 60 + earWob}, {ex + side*12, hy - 37}}, cOrange)
		r.poly([][2]float64{{ex - side*7, hy - 28}, {hx + side*42, hy - 53 + earWob}, {ex + side*8, hy - 38}}, cPink)
	}

	// Head.
	r.outlinedEllipse(hx, hy, 50, 39, 3, cFur)
	r.ellipse(hx-20, hy-18, 18, 13, cOrange)
	r.ellipse(hx+20, hy-18, 18, 13, cOrange)
	// Forehead stripes.
	for i := -1; i <= 1; i++ {
		r.capsule(hx+float64(i)*7, hy-37, hx+float64(i)*6, hy-27, 3.2, cStripe)
	}

	// Cheeks.
	r.ellipse(hx-33, hy+9, 8, 5, color.RGBA{0xff, 0xd1, 0xda, 0xff})
	r.ellipse(hx+33, hy+9, 8, 5, color.RGBA{0xff, 0xd1, 0xda, 0xff})

	// Eyes.
	ey := hy + 2
	for _, side := range []float64{-1, 1} {
		ex := hx + side*20
		switch {
		case asleep || p.Blink > 0.85:
			r.polyline(quadPts(ex-7, ey, ex, ey+5, ex+7, ey, 6), 3.2, cEye)
		case p.Mood == MoodHappy:
			r.polyline(quadPts(ex-7, ey+3, ex, ey-6, ex+7, ey+3, 6), 3.4, cEye)
		case p.Mood == MoodSurprised:
			r.ellipse(ex, ey, 8, 10, cEye)
			r.ellipse(ex+2.5, ey-3.5, 3, 3, cWhite)
		default:
			ry := 9 * (1 - 0.88*p.Blink)
			r.ellipse(ex, ey, 6.5, ry, cEye)
			if ry > 4 {
				r.ellipse(ex+2.2, ey-ry*0.35, 2.4, 2.4, cWhite)
				r.ellipse(ex-2, ey+ry*0.4, 1.2, 1.2, withAlpha(cWhite, 0.8))
			}
		}
	}

	// Nose + mouth.
	r.poly([][2]float64{{hx - 4.5, hy + 12}, {hx + 4.5, hy + 12}, {hx, hy + 17}}, cNose)
	if p.Mood == MoodSurprised {
		r.ellipse(hx, hy+24, 3.5, 4.5, cEye)
	} else if p.Mood == MoodHappy {
		r.polyline(quadPts(hx-9, hy+20, hx, hy+31, hx+9, hy+20, 8), 2.4, cEye)
	} else {
		r.polyline(quadPts(hx-8, hy+21, hx-4, hy+25, hx, hy+18, 5), 2.2, cEye)
		r.polyline(quadPts(hx, hy+18, hx+4, hy+25, hx+8, hy+21, 5), 2.2, cEye)
	}
	// Whiskers.
	for _, side := range []float64{-1, 1} {
		for k := -1; k <= 1; k++ {
			r.capsule(hx+side*38, hy+13+float64(k)*4, hx+side*55, hy+9+float64(k)*8, 1.6, withAlpha(cOutline, 0.8))
		}
	}

	// Keyboard.
	r.roundRect(24, 144, 172, 46, 10, cOutline)
	r.roundRect(27, 147, 166, 40, 8, cKbBody)
	r.roundRect(27, 176, 166, 11, 6, cKbDark)
	for i := 0; i < kbRows*kbCols; i++ {
		x, y, w, h := keyRect(i)
		c := cKey
		if i == p.KeyL && p.KeyLLit > 0.02 {
			c = mix(cKey, cKeyLit, p.KeyLLit)
		}
		if i == p.KeyR && p.KeyRLit > 0.02 {
			c = mix(cKey, cKeyLit, p.KeyRLit)
		}
		r.roundRect(x, y, w, h, 2.5, c)
	}

	// Arms and paws.
	if !asleep {
		for _, side := range []float64{-1, 1} {
			down := p.PawL
			if side > 0 {
				down = p.PawR
			}
			px := 110 + side*27 + side*0
			py := 148 + 9*down
			sx, sy := 110+side*35, 128+headDY*0.3
			r.capsule(sx, sy, px, py-2, 25, cOutline)
			r.capsule(sx, sy, px, py-2, 19, cFur)
			r.outlinedEllipse(px, py, 16, 12, 2.5, cFur)
			for _, tx := range []float64{-5.5, 0, 5.5} {
				r.capsule(px+tx, py+3, px+tx, py+8, 1.6, withAlpha(cOutline, 0.55))
			}
		}
	} else {
		// Sleeping: paws tucked in front of the keyboard.
		for _, side := range []float64{-1, 1} {
			r.outlinedEllipse(110+side*24, 150, 16, 11, 2.5, cFur)
		}
	}

	// Particles.
	for _, h := range p.Hearts {
		a := 1 - h.Age/h.Life
		r.heart(h.X, h.Y-h.Age*22, 5*h.Scale, withAlpha(cHeart, a))
	}
	for _, z := range p.Zs {
		a := math.Sin(math.Pi * math.Min(1, z.Age/z.Life))
		r.letterZ(z.X+math.Sin(z.Age*2.5)*3, z.Y-z.Age*14, 4*z.Scale, withAlpha(cZ, a))
	}
	return r.img
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	if t > 1 {
		t = 1
	}
	f := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t) }
	return color.RGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

// Icon renders a small square face icon (size x size, premultiplied RGBA),
// used for the tray icon and the executable icon.
func Icon(size int) *image.RGBA {
	r := NewRenderer(4)
	m := NewModel(1)
	m.Update(0.1)
	big := r.Render(m.Pose())
	// Crop around the head (design units 48..172 x 12..136).
	x0, y0, side := int(48*4), int(12*4), int(124*4)
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var sr, sg, sb, sa, n int
			ax0, ax1 := x0+x*side/size, x0+(x+1)*side/size
			ay0, ay1 := y0+y*side/size, y0+(y+1)*side/size
			for yy := ay0; yy < ay1; yy++ {
				for xx := ax0; xx < ax1; xx++ {
					c := big.RGBAAt(xx, yy)
					sr += int(c.R)
					sg += int(c.G)
					sb += int(c.B)
					sa += int(c.A)
					n++
				}
			}
			if n > 0 {
				out.SetRGBA(x, y, color.RGBA{uint8(sr / n), uint8(sg / n), uint8(sb / n), uint8(sa / n)})
			}
		}
	}
	return out
}
