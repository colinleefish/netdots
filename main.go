package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed frontend/*
var assets embed.FS

const (
	dashboardWidth = 738
	inspectorWidth = 396
	windowHeight   = 568
)

func main() {
	controller := &Controller{}
	app := application.New(application.Options{
		Name: "NetDots", Description: "Network status at a glance",
		Services: []application.Service{application.NewService(controller), application.NewService(&Backend{})},
		Assets:   application.AssetOptions{Handler: application.BundledAssetFileServer(assets)},
		Mac:      application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
	})
	tray := app.SystemTray.New()
	controller.tray = tray
	tray.SetIcon(grid("g.g.y.r.g"))
	tray.SetTooltip("NetDots · Preview")
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "NetDots", Width: dashboardWidth, Height: windowHeight, URL: "/", DisableResize: true,
		Mac: application.MacWindow{TitleBar: application.MacTitleBarHiddenInset},
	})
	controller.window = win
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) { win.Hide(); e.Cancel() })
	menu := app.NewMenu()
	menu.Add("Open").OnClick(func(*application.Context) { win.UnMinimise(); win.Show().Focus() })
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { app.Quit() })
	tray.SetMenu(menu)
	tray.OnClick(tray.OpenMenu)
	tray.OnRightClick(tray.OpenMenu)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// Inspector keeps the dashboard in place unless the panel would go off screen.
func (c *Controller) Inspector(show bool) {
	w := c.window
	width := dashboardWidth
	if show {
		width += inspectorWidth
	}
	if s, err := w.GetScreen(); err == nil && s != nil {
		area := s.WorkArea
		width = min(width, area.Width)
		x, y := w.Position()
		if x+width > area.X+area.Width {
			w.SetPosition(area.X+area.Width-width, y)
		}
	}
	w.SetSize(width, windowHeight)
}
