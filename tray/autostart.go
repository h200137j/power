package tray

import (
	"fmt"
	"os"
	"path/filepath"
)

const autostartFileName = "power-monitor.desktop"

func autostartPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "autostart", autostartFileName), nil
}

// IsEnabled reports whether the XDG autostart entry currently exists.
func IsEnabled() bool {
	path, err := autostartPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

// Enable writes an XDG autostart .desktop entry that launches this binary
// with --tray so it starts hidden in the tray at login.
func Enable() error {
	path, err := autostartPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}

	content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Power Monitor
Exec=%s --tray
Icon=power-monitor
X-GNOME-Autostart-enabled=true
`, exe)

	return os.WriteFile(path, []byte(content), 0o644)
}

// Disable removes the autostart entry, if present.
func Disable() error {
	path, err := autostartPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
