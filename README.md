# Power Monitor

A native Linux battery and power telemetry app — voltage, current, wattage, health, and charge state, read straight from `/sys/class/power_supply` and rendered as a bench-instrument panel instead of another dashboard.

![Power Monitor screenshot](docs/screenshot.png)

## What it shows

- **Wattage**, live, on an analog needle gauge with a damped-spring sweep
- **Voltage** and **current** (current is derived as `W / V` on hardware that doesn't expose `CURRENT_NOW` directly, like this one)
- **Charge %**, **battery health** (`ENERGY_FULL / ENERGY_FULL_DESIGN`), and **cycle count**
- **Time to full / time remaining**, estimated from the current draw
- A scrolling strip-chart trace of recent wattage
- The battery's real model name and serial number, etched into the nameplate

Everything updates once a second, pushed from the Go backend to the UI over Wails events — the frontend never polls.

## Requirements

- Linux with a `/sys/class/power_supply` battery (most laptops)
- Go 1.25+
- Node 18+
- `libgtk-3-dev` and `libwebkit2gtk-4.1-dev` (or `-4.0-dev` on older distros — see build tag below)
- `libayatana-appindicator3-dev` for the tray icon

## Build & run

```bash
# install the Wails CLI once
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# dev mode, live reload
wails dev -tags webkit2_41

# production build
wails build -tags webkit2_41
```

The `webkit2_41` build tag is needed on distros (like Ubuntu 24.04+) that ship `webkit2gtk-4.1` instead of the older `4.0`. Drop the tag if your system only has `4.0`.

The built binary lands at `build/bin/power`.

### Installing as a `.deb`

There's no installer wizard, just a plain Debian package built from the binary + a desktop entry + icons:

```bash
mkdir -p pkg/deb/DEBIAN pkg/deb/usr/bin pkg/deb/usr/share/applications \
         pkg/deb/usr/share/icons/hicolor/{32x32,256x256}/apps

cp build/bin/power pkg/deb/usr/bin/power-monitor
cp assets/icon-32.png pkg/deb/usr/share/icons/hicolor/32x32/apps/power-monitor.png
cp assets/appicon.png pkg/deb/usr/share/icons/hicolor/256x256/apps/power-monitor.png
# DEBIAN/control and usr/share/applications/power-monitor.desktop are checked into pkg/deb/

dpkg-deb --build --root-owner-group pkg/deb pkg/power-monitor_1.0.0_amd64.deb
sudo dpkg -i pkg/power-monitor_1.0.0_amd64.deb
```

This installs the binary to `/usr/bin/power-monitor`, adds it to your applications menu, and registers the icon in the hicolor theme.

## Usage

Run it directly to open the window, or run with `--tray` to start hidden with only the tray icon:

```bash
power-monitor --tray          # if installed via .deb
./build/bin/power --tray       # if run from the build dir
```

**Tray menu:**
- **Show Window** — bring the window back (clicking the tray icon does the same)
- **Start at Login** — toggles an XDG autostart entry at `~/.config/autostart/power-monitor.desktop` that launches with `--tray`
- **Quit** — actually exits the app

Closing the window with its close button hides it to the tray rather than quitting; the tray's **Quit** is the real exit.

### The tray icon

Most GNOME tray implementations (including Ubuntu's `ubuntu-appindicators` extension) never render a text label next to a status icon — only the icon graphic itself shows in the panel. So the current wattage is drawn directly into the tray icon's pixels each second: a small filled circle, copper while charging and teal while discharging, with the rounded watt number inside it. Hovering it still shows the fuller tooltip (`Power Monitor — Charging · 9.1W`).

## How it works

The `battery` package reads each device's `uevent` file under `/sys/class/power_supply` in one pass and parses it into a single snapshot. It handles both sysfs variants transparently:

- **Energy-based** (this laptop): `POWER_NOW`, `ENERGY_NOW/FULL/FULL_DESIGN` in µW/µWh
- **Charge-based** (common on other hardware): `CURRENT_NOW`, `CHARGE_NOW/FULL/FULL_DESIGN` in µA/µAh

Whichever fields are present, voltage/current/power/energy are normalized to volts, amps, watts, and watt-hours, and missing values (like current on this laptop) are derived from the ones that exist.

A poller goroutine in `app.go` re-reads sysfs every second and emits a `power:update` event; the React frontend also fetches an immediate snapshot on mount so the UI never sits blank waiting for the first tick.

## Project structure

```
power/
├── main.go               # window options, --tray flag, wails.Run
├── app.go                 # poller goroutine, GetPowerInfo binding
├── battery/
│   ├── battery.go         # sysfs discovery + parsing
│   └── battery_test.go
├── tray/
│   ├── tray.go             # system tray menu
│   ├── icon.go              # renders the live wattage into the tray icon
│   └── autostart.go        # XDG autostart entry management
├── assets/
│   ├── icon.svg             # source icon
│   └── assets.go            # embedded tray icon PNG
├── pkg/deb/                 # .deb package skeleton (DEBIAN/control, .desktop entry)
└── frontend/
    └── src/
        ├── App.tsx
        ├── App.css
        └── components/
            ├── Nameplate.tsx     # model/serial + status LED
            ├── NeedleGauge.tsx   # the analog wattage gauge
            ├── LcdReadout.tsx    # multimeter-style digit tiles
            └── StripChart.tsx    # scrolling wattage trace
```

## Testing

```bash
go test ./...
```

`battery_test.go` covers both sysfs variants against fixture data, including this exact laptop's real field layout.

## Known issue

Closing the window relies on Wails' `HideWindowOnClose` option (GTK's `gtk_widget_hide_on_delete`). It's tested via the tray's own show/hide/quit actions, which are solid — but if the native close (X) button ever crashes the window on your system, use the tray's **Quit** instead and open an issue.
