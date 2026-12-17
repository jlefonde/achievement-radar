package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name:        "Achievement Radar",
		Description: "Find out which of your Steam games just got new achievements",
		Services:    []application.Service{},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Achievement Radar",
		Width:            1280,
		Height:           800,
		MinWidth:         960,
		MinHeight:        640,
		BackgroundColour: application.NewRGB(0x0F, 0x10, 0x12),
		URL:              "/",
		Frameless:        true,
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
