package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type Controller struct {
	tray   *application.SystemTray
	window *application.WebviewWindow
}

func (c *Controller) Preview(states string, square bool) {
	if len(states) != 9 || strings.Trim(states, "gyru.") != "" {
		return
	}
	if states == "........." {
		states = "....u...."
	}
	c.tray.SetIcon(renderGrid(states, square))
	summary := fmt.Sprintf("NetDots · Preview · %d healthy · %d slow · %d offline", strings.Count(states, "g"), strings.Count(states, "y"), strings.Count(states, "r"))
	if strings.Trim(states, "u.") == "" {
		summary = "NetDots · No active results"
	}

	c.tray.SetTooltip(summary)
}
func grid(states string) []byte { return renderGrid(states, false) }
func renderGrid(states string, square bool) []byte {
	colors := map[rune]color.RGBA{'g': {30, 197, 140, 255}, 'y': {246, 172, 47, 255}, 'r': {243, 88, 86, 255}, 'u': {151, 162, 177, 255}}
	img := image.NewRGBA(image.Rect(0, 0, 36, 36))
	for i, s := range states {
		for x := -4; x <= 4; x++ {
			for y := -4; y <= 4; y++ {
				if square || x*x+y*y <= 19 {
					img.SetRGBA(6+i%3*12+x, 6+i/3*12+y, colors[s])
				}
			}
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err)
	}
	return b.Bytes()
}
