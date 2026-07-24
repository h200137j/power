// Package battery reads live power telemetry from Linux's /sys/class/power_supply
// sysfs interface.
package battery

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// sysfsRoot is a var (not const) so tests can point it at a fixture directory.
var sysfsRoot = "/sys/class/power_supply"

// Info is a snapshot of battery and AC state at one point in time.
type Info struct {
	Present       bool
	Status        string // Charging / Discharging / Full / Unknown
	ModelName     string
	SerialNumber  string
	CapacityPct   int
	VoltageV      float64
	CurrentA      float64
	PowerW        float64
	EnergyNowWh   float64
	EnergyFullWh  float64
	HealthPct     float64
	CycleCount    int
	TimeRemaining time.Duration
	ACOnline      bool
}

// Read discovers the first battery and mains/USB power supply under sysfsRoot
// and returns their combined state.
func Read() (Info, error) {
	entries, err := os.ReadDir(sysfsRoot)
	if err != nil {
		return Info{}, err
	}

	var info Info
	for _, e := range entries {
		vals, err := readUevent(filepath.Join(sysfsRoot, e.Name(), "uevent"))
		if err != nil {
			continue
		}
		switch vals["TYPE"] {
		case "Battery":
			if !info.Present {
				acOnline := info.ACOnline
				info = parseBattery(vals)
				info.ACOnline = acOnline
			}
		case "Mains", "USB":
			if vals["ONLINE"] == "1" {
				info.ACOnline = true
			}
		}
	}
	return info, nil
}

func readUevent(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	vals := make(map[string]string)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, value, ok := strings.Cut(sc.Text(), "=")
		if !ok {
			continue
		}
		vals[strings.TrimPrefix(key, "POWER_SUPPLY_")] = value
	}
	return vals, sc.Err()
}

func parseBattery(v map[string]string) Info {
	info := Info{
		Present:      v["PRESENT"] == "1",
		Status:       orUnknown(v["STATUS"]),
		ModelName:    v["MODEL_NAME"],
		SerialNumber: v["SERIAL_NUMBER"],
		CapacityPct:  atoi(v["CAPACITY"]),
		CycleCount:   atoi(v["CYCLE_COUNT"]),
	}

	voltageV := microToUnit(v["VOLTAGE_NOW"])
	info.VoltageV = voltageV

	switch {
	case v["POWER_NOW"] != "":
		info.PowerW = microToUnit(v["POWER_NOW"])
		if voltageV > 0 {
			info.CurrentA = info.PowerW / voltageV
		}
	case v["CURRENT_NOW"] != "":
		info.CurrentA = microToUnit(v["CURRENT_NOW"])
		info.PowerW = voltageV * info.CurrentA
	}

	var energyFullDesignWh float64
	switch {
	case v["ENERGY_NOW"] != "":
		info.EnergyNowWh = microToUnit(v["ENERGY_NOW"])
		info.EnergyFullWh = microToUnit(v["ENERGY_FULL"])
		energyFullDesignWh = microToUnit(v["ENERGY_FULL_DESIGN"])
	case v["CHARGE_NOW"] != "" && voltageV > 0:
		info.EnergyNowWh = microToUnit(v["CHARGE_NOW"]) * voltageV
		info.EnergyFullWh = microToUnit(v["CHARGE_FULL"]) * voltageV
		energyFullDesignWh = microToUnit(v["CHARGE_FULL_DESIGN"]) * voltageV
	}
	if energyFullDesignWh > 0 {
		info.HealthPct = info.EnergyFullWh / energyFullDesignWh * 100
	}

	if info.PowerW > 0 {
		switch info.Status {
		case "Discharging":
			info.TimeRemaining = time.Duration(info.EnergyNowWh / info.PowerW * float64(time.Hour))
		case "Charging":
			remainingWh := info.EnergyFullWh - info.EnergyNowWh
			if remainingWh > 0 {
				info.TimeRemaining = time.Duration(remainingWh / info.PowerW * float64(time.Hour))
			}
		}
	}

	return info
}

func orUnknown(s string) string {
	if s == "" {
		return "Unknown"
	}
	return s
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// microToUnit converts a sysfs micro-unit string (µV, µA, µW, µWh, µAh) to its base unit.
func microToUnit(s string) float64 {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return n / 1e6
}
