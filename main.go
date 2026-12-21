package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	windowWidth  = 738
	windowHeight = 568
	popupWidth   = 336
	popupHeight  = 408
)

func main() {
	backend := &Backend{}
	controller := &Controller{}
	app := application.New(application.Options{
		Name: "NetDots", Description: "Network status at a glance",
		Services: []application.Service{application.NewService(controller), application.NewService(backend)},
		Assets:   application.AssetOptions{Handler: application.BundledAssetFileServer(assets)},
		Mac:      application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
	})
	controller.app = app
	tray := app.SystemTray.New()
	controller.tray = tray
	tray.SetIcon(grid("uuuuuuuuu"))
	tray.SetTooltip("NetDots · No active results")
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "NetDots", Width: windowWidth, Height: windowHeight, URL: "/",
		MinWidth: windowWidth, MinHeight: windowHeight, MaxWidth: windowWidth, MaxHeight: windowHeight,
		DisableResize: true, MaximiseButtonState: application.ButtonDisabled, FullscreenButtonState: application.ButtonDisabled,
		Mac: application.MacWindow{
			TitleBar:           application.MacTitleBarHiddenInset,
			CollectionBehavior: application.MacWindowCollectionBehaviorFullScreenNone,
		},
	})
	controller.window = win
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) { win.Hide(); e.Cancel() })
	restoreFixedSize := func(*application.WindowEvent) {
		if win.IsFullscreen() {
			win.UnFullscreen()
		}
		if win.IsMaximised() {
			win.UnMaximise()
		}
		win.SetSize(windowWidth, windowHeight)
	}
	win.RegisterHook(events.Common.WindowMaximise, restoreFixedSize)
	win.RegisterHook(events.Common.WindowFullscreen, restoreFixedSize)
	popup := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "NetDots Status", Width: popupWidth, Height: popupHeight, URL: "/?view=tray",
		Hidden: true, Frameless: true, AlwaysOnTop: true, DisableResize: true,
		HideOnFocusLost: true, HideOnEscape: true,
		BackgroundColour: application.NewRGB(255, 255, 255),
		Mac: application.MacWindow{
			CollectionBehavior: application.MacWindowCollectionBehaviorCanJoinAllSpaces | application.MacWindowCollectionBehaviorFullScreenAuxiliary,
		},
	})
	controller.popup = popup
	popup.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) { popup.Hide(); e.Cancel() })
	tray.AttachWindow(popup).WindowOffset(6)
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		go controller.watchStatus(app.Context(), backend.manager)
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
