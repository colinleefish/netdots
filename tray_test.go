package main

import (
	"bytes"
	"image/png"

	"testing"
)

func TestGrid(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(grid("ggggygrgg")))
	if err != nil {
		t.Fatal(err)
	}
	r, g, _, _ := img.At(12, 60).RGBA()
	if r <= g {
		t.Fatal("slot seven should be red")
	}
}
func TestPreviewIcons(t *testing.T) {
	for _, square := range []bool{false, true} {
		img, err := png.Decode(bytes.NewReader(renderGrid("g.g.y.r.g", square)))
		if err != nil {
			t.Fatal(err)
		}
		r, g, b, a := img.At(36, 12).RGBA()
		if a == 0 || r>>8 != 151 || g>>8 != 162 || b>>8 != 177 {
			t.Error("empty slot is not gray")
		}
		if _, _, _, a := img.At(4, 4).RGBA(); (a != 0) != square {
			t.Error("unexpected corner coverage")
		}
	}
}

func TestTrayEqualSize(t *testing.T) {
	weight := func(states string) uint64 {
		img, err := png.Decode(bytes.NewReader(renderGrid(states, true)))
		if err != nil {
			t.Fatal(err)
		}
		var n uint64
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				_, _, _, a := img.At(x, y).RGBA()
				n += uint64(a)
			}
		}
		return n
	}
	green, yellow, red := weight("ggggggggg"), weight("yyyyyyyyy"), weight("rrrrrrrrr")
	if green != yellow || yellow != red {
		t.Fatalf("slot sizes differ green=%d yellow=%d red=%d", green, yellow, red)
	}
}
