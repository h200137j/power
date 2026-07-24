package main

import (
	"embed"
	"flag"

	"power/tray"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
)

//go:embed all:frontend/dist
var distFS embed.FS

func main() {
	trayFlag := flag.Bool("tray", false, "start hidden in the system tray")
	flag.Parse()

	t := tray.New()
	go t.Run()

	app := NewApp(t)

	err := wails.Run(&options.App{
		Title:     "Power Monitor",
		Width:     860,
		Height:    680,
		MinWidth:  680,
		MinHeight: 580,
		AssetServer: &assetserver.Options{
			Assets: distFS,
		},
		BackgroundColour:  &options.RGBA{R: 20, G: 23, B: 28, A: 1},
		StartHidden:       *trayFlag,
		HideWindowOnClose: true,
		Linux: &linux.Options{
			ProgramName: "power-monitor",
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
