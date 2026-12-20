package main

import (
	"bytes"
	"image/png"
	"net"
	"testing"
)

func TestGrid(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(grid("ggggygrgg")))
	if err != nil {
		t.Fatal(err)
	}
	r, g, _, _ := img.At(6, 30).RGBA()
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
	c := Controller{}
	if _, err = c.Check("TCP", l.Addr().String()); err != nil {
		t.Fatal(err)
	}
	if _, err = c.Check("HTTPS", "file:///tmp"); err == nil {
		t.Fatal("accepted invalid URL")
	}
}
