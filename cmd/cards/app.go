package main

import (
	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const title = "Knifedrop Card Builder"

// open shows the page until you close it.
func open(s *server) error {
	app := application.New(application.Options{
		Name:           title,
		LogLevel:       slog.LevelWarn,
		Assets:         application.AssetOptions{Handler: s.handler(), DisableLogging: true},
		Mac:            application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		SingleInstance: onlyOne(),
		Server:         application.ServerOptions{Host: "127.0.0.1", Port: 4180}, // nobody else on your network can reach it
	})
	s.choose = chooser(app)
	app.Window.NewWithOptions(application.WebviewWindowOptions{Title: title, Width: 1280, Height: 860, MinWidth: 700, MinHeight: 480})
	return app.Run()
}
