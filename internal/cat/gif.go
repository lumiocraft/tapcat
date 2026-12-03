package cat

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"io"
)

// Frame is one rendered preview frame.
type Frame struct {
	Img     *image.RGBA
	DelayCS int
}

// DemoFrames renders a short scripted typing demo (used for the README GIF
// and the --export-gif flag). bg is the backdrop colour the frames are
// composited on, since GIF has no partial transparency.
func DemoFrames(scale float64, bg color.RGBA) []*image.Paletted {
	r := NewRenderer(scale)
	m := NewModel(7)
	const fps = 25
	dt := 1.0 / fps
	type ev struct {
		at   float64
		side Side
	}
	var evs []ev
	// A burst of typing, a pause, a faster burst, then silence (it dozes off).
	t := 0.4
	for i := 0; i < 14; i++ {
		evs = append(evs, ev{t, Side(1 + i%2)})
		t += 0.17
	}
	t += 0.9
	for i := 0; i < 36; i++ {
		evs = append(evs, ev{t, Side(1 + (i/2)%2)})
		t += 0.085
	}
	evs = append(evs, ev{t + 0.1, SideBoth})
	total := t + 2.3
	// Fast-forward the sleep: after the last key, jump idle time so the demo
	// shows the nap without a 45 second GIF.
	var out []*image.Paletted
	k := 0
	skipped := false
	for now := 0.0; now < total+3.0; now += dt {
		for k < len(evs) && evs[k].at <= now {
			m.OnKey(evs[k].side)
			k++
		}
		if k == len(evs) && !skipped && now > total {
			m.idle = sleepAfter - 0.2
			skipped = true
		}
		m.Update(dt)
		out = append(out, toPaletted(r.Render(m.Pose()), bg))
	}
	return out
}

func toPaletted(src *image.RGBA, bg color.RGBA) *image.Paletted {
	flat := image.NewRGBA(src.Bounds())
	draw.Draw(flat, flat.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), src, image.Point{}, draw.Over)
	pal := image.NewPaletted(src.Bounds(), palette(bg))
	draw.Draw(pal, pal.Bounds(), flat, image.Point{}, draw.Src)
	return pal
}

var palCache color.Palette

// palette is built from the app's own colours and their anti-aliasing blends, so
// the flat art keeps its exact colours in a 256 colour GIF.
func palette(bg color.RGBA) color.Palette {
	if palCache == nil {
		brand := []color.RGBA{cOutline, cFur, cOrange, cStripe, cPink, cNose, cEye, cWhite, cKbBody, cKbDark, cKey, cKeyLit, cHeart, cZ}
		bases := []color.RGBA{bg, cOutline, cFur, cKbBody, cKbDark}
		palCache = append(palCache, bg)
		for _, c := range brand {
			palCache = append(palCache, c)
		}
		for _, c := range brand {
			for _, b := range bases {
				for _, t := range []float64{0.25, 0.5, 0.75} {
					palCache = append(palCache, mix(b, c, t))
				}
			}
		}
		// Blends between key lit and key colour (key press flash).
		for i := 1; i < 6 && len(palCache) < 256; i++ {
			palCache = append(palCache, mix(cKey, cKeyLit, float64(i)/6))
		}
	}
	if len(palCache) > 256 {
		palCache = palCache[:256]
	}
	return palCache
}

// WriteGIF encodes frames as a looping animated GIF.
func WriteGIF(w io.Writer, frames []*image.Paletted, delayCS int) error {
	g := &gif.GIF{LoopCount: 0}
	for _, f := range frames {
		g.Image = append(g.Image, f)
		g.Delay = append(g.Delay, delayCS)
	}
	return gif.EncodeAll(w, g)
}
