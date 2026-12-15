package main

import (
	"embed"
	"log"
	"os"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func hasAutostartFlag(args []string) bool {
	for _, arg := range args {
		trimmed := strings.TrimSpace(strings.ToLower(arg))
		if trimmed == "--autostart" || trimmed == "-autostart" {
			return true
		}
	}
	return false
}

func main() {
	isAutostart := hasAutostartFlag(os.Args[1:])
	app := NewApp(isAutostart)

	initWidth, initHeight := 420, 540
	if isAutostart {
		initWidth, initHeight = 312, 56
	}

	err := wails.Run(&options.App{
		Title:            "Zapret Island",
		Width:            initWidth,
		Height:           initHeight,
		MinWidth:         260,
		MinHeight:        52,
		DisableResize:    true,
		Frameless:        true,
		StartHidden:      isAutostart,
		AlwaysOnTop:      false,
		BackgroundColour: &options.RGBA{R: 14, G: 16, B: 22, A: 255},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:     app.startup,
		OnDomReady:    app.domReady,
		OnBeforeClose: app.beforeClose,
		OnShutdown:    app.shutdown,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent:              false,
			WindowIsTranslucent:               false,
			DisableFramelessWindowDecorations: true,
			BackdropType:                      windows.None,
			DisableWindowIcon:                 false,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
