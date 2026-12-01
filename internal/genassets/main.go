// genassets renders the README images and the app icon with the real renderer.
// Usage: go run ./internal/genassets
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"

	"github.com/lumiocraft/lumio-tapcat/internal/cat"
)

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func savePNG(path string, img image.Image) {
	f, err := os.Create(path)
	must(err)
	defer f.Close()
	must(png.Encode(f, img))
}

func main() {
	must(os.MkdirAll("assets", 0o755))

	// 1. Demo GIF.
	f, err := os.Create("assets/demo.gif")
	must(err)
	must(cat.WriteGIF(f, cat.DemoFrames(1.25, color.RGBA{0xf5, 0xf1, 0xe8, 0xff}), 4))
	f.Close()

	// 2. Poses sheet.
	r := cat.NewRenderer(1.5)
	poses := []cat.Pose{}
	m := cat.NewModel(1)
	m.Update(0.1)
	poses = append(poses, m.Pose())
	m.OnKey(cat.SideLeft)
	m.Update(0.03)
	poses = append(poses, m.Pose())
	m.OnKey(cat.SideRight)
	m.Update(0.04)
	p := m.Pose()
	p.Mood = cat.MoodHappy
	p.Hearts = []cat.Floaty{{X: 90, Y: 40, Age: 0.3, Life: 1.6, Scale: 1.2}}
	poses = append(poses, p)
	p.Mood = cat.MoodAsleep
	p.Hearts = nil
	p.Zs = []cat.Floaty{{X: 150, Y: 52, Age: 0.9, Life: 2.4, Scale: 1}}
	poses = append(poses, p)
	w, h := r.W, r.H
	sheet := image.NewRGBA(image.Rect(0, 0, w*4, h))
	draw.Draw(sheet, sheet.Bounds(), &image.Uniform{color.RGBA{0xf5, 0xf1, 0xe8, 0xff}}, image.Point{}, draw.Src)
	for i, pp := range poses {
		img := r.Render(pp)
		draw.Draw(sheet, image.Rect(i*w, 0, (i+1)*w, h), img, image.Point{}, draw.Over)
	}
	savePNG("assets/poses.png", sheet)

	// 3. Avatar (profile picture suggestion): cat face on a Lumio violet tile.
	const A = 512
	av := image.NewRGBA(image.Rect(0, 0, A, A))
	draw.Draw(av, av.Bounds(), &image.Uniform{color.RGBA{0xe0, 0x78, 0x56, 0xff}}, image.Point{}, draw.Src)
	face := cat.Icon(360)
	draw.Draw(av, image.Rect(76, 96, 76+360, 96+360), face, image.Point{}, draw.Over)
	savePNG("assets/lumio-avatar.png", av)

	// 4. ICO with PNG-compressed images.
	sizes := []int{16, 32, 48, 64, 128, 256}
	var blobs [][]byte
	for _, s := range sizes {
		var b bytes.Buffer
		must(png.Encode(&b, cat.Icon(s)))
		blobs = append(blobs, b.Bytes())
	}
	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, [3]uint16{0, 1, uint16(len(sizes))})
	off := 6 + 16*len(sizes)
	for i, s := range sizes {
		d := byte(s)
		if s == 256 {
			d = 0
		}
		ico.Write([]byte{d, d, 0, 0})
		binary.Write(&ico, binary.LittleEndian, [2]uint16{1, 32})
		binary.Write(&ico, binary.LittleEndian, uint32(len(blobs[i])))
		binary.Write(&ico, binary.LittleEndian, uint32(off))
		off += len(blobs[i])
	}
	for _, b := range blobs {
		ico.Write(b)
	}
	must(os.WriteFile("assets/lumio-tapcat.ico", ico.Bytes(), 0o644))
}
