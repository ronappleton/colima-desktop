package main

import (
	"embed"
	"log"

	"github.com/ronappleton/colima-desktop/app"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed assets/trayTemplate.png
var trayIcon []byte

func main() {
	settingsService := app.NewSettingsService()
	engineService := app.NewEngineService(settingsService)

	appOptions := application.Options{
		Name:        "Container Desktop",
		Description: "Container Desktop for Docker and Colima",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Services: []application.Service{
			application.NewService(settingsService),
			application.NewService(engineService),
		},
	}

	app := application.New(appOptions)

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "Container Desktop",
		Width:     1200,
		Height:    800,
		MinWidth:  900,
		MinHeight: 600,
		Hidden:    true,
	})

	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetLabel("Container Desktop")

	trayMenu := application.NewMenu()
	trayMenu.Add("Show Dashboard").OnClick(func(_ *application.Context) {
		window.Show()
		window.Focus()
	})
	trayMenu.Add("Options").OnClick(func(_ *application.Context) {
		window.Show()
		window.Focus()
		app.Event.Emit("ui:open-settings")
	})
	trayMenu.AddSeparator()
	trayMenu.Add("Quit").OnClick(func(_ *application.Context) {
		app.Quit()
	})

	tray.SetMenu(trayMenu)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
