package main

import (
	"context"
	"log"
	"time"

	"power/battery"
	"power/tray"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx  context.Context
	tray *tray.Tray
}

// NewApp creates a new App application struct
func NewApp(t *tray.Tray) *App {
	return &App{tray: t}
}

// startup is called when the app starts. The context is saved so we can
// call the runtime methods, and the sysfs poller is started.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.tray.SetContext(ctx)
	go a.pollLoop(ctx)
}

// pollLoop reads battery/AC state from sysfs every second and pushes it to
// the frontend as a "power:update" event.
func (a *App) pollLoop(ctx context.Context) {
	emit := func() {
		info, err := battery.Read()
		if err != nil {
			log.Printf("battery: read failed: %v", err)
			return
		}
		runtime.EventsEmit(ctx, "power:update", info)
		a.tray.SetStatus(info.PowerW, info.Status)
	}

	emit()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			emit()
		}
	}
}

// GetPowerInfo returns an immediate snapshot of battery/AC state, used by
// the frontend on mount so it doesn't have to wait for the first poll tick.
func (a *App) GetPowerInfo() (battery.Info, error) {
	return battery.Read()
}
