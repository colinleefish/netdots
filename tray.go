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
	tray *application.SystemTray
	quit func()
}

func (c *Controller) Quit() { c.quit() }
func (c *Controller) Update(states string, demos int) {
	if demos < 0 || demos > 9 || len(states) != 9 || strings.Trim(states, "gyru") != "" {
		return
	}
	c.tray.SetIcon(grid(states))
	summary := fmt.Sprintf("NetDots · %d healthy · %d slow · %d offline", strings.Count(states, "g"), strings.Count(states, "y"), strings.Count(states, "r"))
	if states == "uuuuuuuuu" {
		summary = "NetDots · No active results"
	}
	if demos > 0 {
		summary += fmt.Sprintf(" · %d demo", demos)
	}
	c.tray.SetTooltip(summary)
}

func grid(states string) []byte {
	colors := map[rune]color.RGBA{'g': {30, 197, 140, 255}, 'y': {246, 172, 47, 255}, 'r': {243, 88, 86, 255}, 'u': {151, 162, 177, 255}}
	img := image.NewRGBA(image.Rect(0, 0, 36, 36))
	for i, s := range states {
		for x := -4; x <= 4; x++ {
			for y := -4; y <= 4; y++ {
				if x*x+y*y <= 19 {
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
