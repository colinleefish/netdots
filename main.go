package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed frontend/*
var assets embed.FS

func main() {
	controller := &Controller{}
	app := application.New(application.Options{
		Name: "NetDots", Description: "Network status at a glance",
		Services: []application.Service{application.NewService(controller)},
		Assets:   application.AssetOptions{Handler: application.BundledAssetFileServer(assets)},
		Mac:      application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
	})
	tray := app.SystemTray.New()
	controller.tray = tray
	controller.quit = app.Quit
	tray.SetIcon(grid("ggggygrgg"))
	tray.SetTooltip("NetDots · Demo")
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "NetDots", Width: 380, Height: 520, URL: "/", Frameless: true, AlwaysOnTop: true,
		Hidden: os.Getenv("NETDOTS_PREVIEW") != "1", DisableResize: true, HideOnEscape: true, HideOnFocusLost: true,
		Windows: application.WindowsWindow{HiddenOnTaskbar: true},
	})
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) { win.Hide(); e.Cancel() })
	tray.AttachWindow(win).WindowOffset(5)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
