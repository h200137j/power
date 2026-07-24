// Package tray puts Power Monitor in the system tray, with a menu to
// show the window, toggle autostart, and quit.
package tray

import (
	"context"

	"power/assets"

	"github.com/energye/systray"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Tray owns the system tray icon/menu and the Wails context needed to
// show/quit the window from it.
type Tray struct {
	ctx context.Context
}

// New creates a Tray.
func New() *Tray {
	return &Tray{}
}

// SetContext supplies the Wails runtime context once OnStartup has run.
func (t *Tray) SetContext(ctx context.Context) {
	t.ctx = ctx
}

// Run blocks running the tray's event loop; call it from its own goroutine.
func (t *Tray) Run() {
	systray.Run(t.onReady, t.onExit)
}

func (t *Tray) showWindow() {
	if t.ctx == nil {
		return
	}
	wailsRuntime.WindowShow(t.ctx)
	wailsRuntime.WindowUnminimise(t.ctx)
}

func (t *Tray) onReady() {
	systray.SetIcon(assets.TrayIconPNG)
	systray.SetTitle("Power Monitor")
	systray.SetTooltip("Power Monitor")
	systray.SetOnClick(func(menu systray.IMenu) {
		if menu != nil {
			menu.ShowMenu()
			return
		}
		t.showWindow()
	})

	mShow := systray.AddMenuItem("Show Window", "Show the Power Monitor window")
	mShow.Click(t.showWindow)

	systray.AddSeparator()

	mAutostart := systray.AddMenuItemCheckbox("Start at Login", "Launch Power Monitor automatically at login", IsEnabled())
	mAutostart.Click(func() {
		if mAutostart.Checked() {
			if err := Disable(); err == nil {
				mAutostart.Uncheck()
			}
		} else {
			if err := Enable(); err == nil {
				mAutostart.Check()
			}
		}
	})

	systray.AddSeparator()

	mQuit := systray.AddMenuItem("Quit", "Quit Power Monitor")
	mQuit.Click(func() {
		if t.ctx != nil {
			wailsRuntime.Quit(t.ctx)
		}
	})
}

func (t *Tray) onExit() {}
