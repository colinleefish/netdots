package main

import (
	"bytes"
	"image/png"
	"net"
	"testing"
	"time"

	"github.com/colinleefish/netdots/internal/monitor"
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
func TestCheck(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if _, err = monitor.Probe(t.Context(), "TCP", l.Addr().String(), time.Second); err != nil {
		t.Fatal(err)
	}
	if _, err = monitor.Probe(t.Context(), "HTTPS", "file:///tmp", time.Second); err == nil {
		t.Fatal("accepted invalid URL")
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
