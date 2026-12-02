// TapCat: a tiny cat that taps along with your typing.
package main

import (
	"flag"
	"fmt"
	"image/color"
	"os"

	"github.com/lumiocraft/tapcat/internal/cat"
)

var version = "1.0.1"

func main() {
	var (
		gifOut  = flag.String("export-gif", "", "write a demo animation to this .gif file and exit")
		scale   = flag.Float64("scale", 0, "cat size multiplier (0.6 tiny .. 1.4 large); default uses your saved size")
		showVer = flag.Bool("version", false, "print the version and exit")
	)
	flag.Parse()
	if *scale != 0 && (*scale < 0.6 || *scale > 1.4) {
		fmt.Fprintln(os.Stderr, "tapcat: -scale must be between 0.6 and 1.4 (0 uses your saved size)")
		os.Exit(2)
	}
	if *showVer {
		fmt.Println("TapCat", version)
		return
	}
	if *gifOut != "" {
		s := *scale
		if s <= 0 {
			s = 1
		}
		f, err := os.Create(*gifOut)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		frames := cat.DemoFrames(s, color.RGBA{0xf5, 0xf1, 0xe8, 0xff})
		if err := cat.WriteGIF(f, frames, 4); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := run(*scale); err != nil {
		fmt.Fprintln(os.Stderr, "tapcat:", err)
		os.Exit(1)
	}
}
