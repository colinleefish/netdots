package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"time"

	"github.com/colinleefish/netdots/internal/monitor"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	trayIconSize = 72
	trayHalf     = 8
)

type Controller struct {
	tray   *application.SystemTray
	window *application.WebviewWindow
	popup  *application.WebviewWindow
	app    *application.App
}

func trayStates(status monitor.Status) string {
	var states [monitor.Size]byte
	for i, result := range status.Results {
		states[i] = 'u'
		if status.Paused || !status.Config.Slots[i].Enabled {
			continue
		}
		switch result.State {
		case "healthy":
			states[i] = 'g'
		case "slow":
			states[i] = 'y'
		case "offline":
			states[i] = 'r'
		}
	}
	return string(states[:])
}

func (c *Controller) watchStatus(ctx context.Context, manager *monitor.Manager) {
	var previous string
	var square bool
	for {
		select {
		case <-ctx.Done():
			return
		case <-manager.Changes():
		}
		// Batch checks finishing close together, including the initial round.
		select {
		case <-ctx.Done():
			return
		case <-time.After(50 * time.Millisecond):
		}
		// Any change queued during the batch is included in the next snapshot.
		select {
		case <-manager.Changes():
		default:
		}
		status := manager.Status()
		states := trayStates(status)
		isSquare := status.Config.Shape == "square"
		if states != previous || square != isSquare {
			previous, square = states, isSquare
			c.tray.SetIcon(renderGrid(states, square))
			c.tray.SetTooltip(traySummary(states))
		}
		c.app.Event.Emit("monitor-status", status)
	}
}

func (c *Controller) OpenDashboard() {
	if c.popup != nil {
		c.popup.Hide()
	}
	if c.window == nil {
		return
	}
	c.window.UnMinimise()
	c.window.Show().Focus()
	if c.app != nil {
		c.app.Event.Emit("show-page", "dashboard")
	}
}

func (c *Controller) Quit() {
	if c.app != nil {
		c.app.Quit()
	}
}
func grid(states string) []byte { return renderGrid(states, false) }

func traySummary(states string) string {
	summary := fmt.Sprintf("NetDots · %d healthy · %d slow · %d offline", strings.Count(states, "g"), strings.Count(states, "y"), strings.Count(states, "r"))
	if strings.Trim(states, "u.") == "" {
		summary = "NetDots · No active results"
	}
	return summary
}

func coverSquare(dx, dy, half float64) float64 {
	cx := min(1, max(0, half+0.5-math.Abs(dx)))
	cy := min(1, max(0, half+0.5-math.Abs(dy)))
	return cx * cy
}

func coverCircle(dx, dy, radius float64) float64 {
	return min(1, max(0, radius+0.5-math.Hypot(dx, dy)))
}

func renderGrid(states string, square bool) []byte {
	gray := color.RGBA{151, 162, 177, 255}
	colors := map[rune]color.RGBA{
		'g': {30, 197, 140, 255},
		'y': {230, 160, 40, 255},
		'r': {243, 88, 86, 255},
		'u': gray,
		'.': gray,
	}
	img := image.NewRGBA(image.Rect(0, 0, trayIconSize, trayIconSize))
	pitch := float64(trayIconSize) / 3
	for i, state := range states {
		cx := pitch/2 + float64(i%3)*pitch
		cy := pitch/2 + float64(i/3)*pitch
		fill := colors[state]
		minX := int(math.Floor(cx - trayHalf - 1))
		maxX := int(math.Ceil(cx + trayHalf + 1))
		minY := int(math.Floor(cy - trayHalf - 1))
		maxY := int(math.Ceil(cy + trayHalf + 1))
		for y := minY; y <= maxY; y++ {
			for x := minX; x <= maxX; x++ {
				if x < 0 || y < 0 || x >= trayIconSize || y >= trayIconSize {
					continue
				}
				dx := float64(x) + 0.5 - cx
				dy := float64(y) + 0.5 - cy
				coverage := coverCircle(dx, dy, trayHalf)
				if square {
					coverage = coverSquare(dx, dy, trayHalf)
				}
				if coverage <= 0 {
					continue
				}
				img.SetRGBA(x, y, color.RGBA{
					R: uint8(float64(fill.R)*coverage + 0.5),
					G: uint8(float64(fill.G)*coverage + 0.5),
					B: uint8(float64(fill.B)*coverage + 0.5),
					A: uint8(coverage*255 + 0.5),
				})
			}
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err)
	}
	return b.Bytes()
}
