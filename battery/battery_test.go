package battery

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFixture(t *testing.T, root, name, content string) {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "uevent"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// This laptop's real sysfs layout: energy-based, no CURRENT_NOW, AC charging.
func TestRead_EnergyVariant_Charging(t *testing.T) {
	root := t.TempDir()
	sysfsRoot = root
	t.Cleanup(func() { sysfsRoot = "/sys/class/power_supply" })

	writeFixture(t, root, "BAT0", `POWER_SUPPLY_NAME=BAT0
POWER_SUPPLY_TYPE=Battery
POWER_SUPPLY_STATUS=Charging
POWER_SUPPLY_PRESENT=1
POWER_SUPPLY_TECHNOLOGY=Li-ion
POWER_SUPPLY_CYCLE_COUNT=829
POWER_SUPPLY_VOLTAGE_MIN_DESIGN=11460000
POWER_SUPPLY_VOLTAGE_NOW=12115000
POWER_SUPPLY_POWER_NOW=22198000
POWER_SUPPLY_ENERGY_FULL_DESIGN=82855000
POWER_SUPPLY_ENERGY_FULL=51489000
POWER_SUPPLY_ENERGY_NOW=44418000
POWER_SUPPLY_CAPACITY=86
POWER_SUPPLY_CAPACITY_LEVEL=Normal
POWER_SUPPLY_MODEL_NAME=HB9790T7ECW-32T
POWER_SUPPLY_MANUFACTURER=Sunwoda-H
POWER_SUPPLY_SERIAL_NUMBER=5905
`)
	writeFixture(t, root, "AC0", `POWER_SUPPLY_NAME=AC0
POWER_SUPPLY_TYPE=Mains
POWER_SUPPLY_ONLINE=1
`)

	info, err := Read()
	if err != nil {
		t.Fatal(err)
	}
	if !info.Present {
		t.Fatal("expected battery present")
	}
	if info.Status != "Charging" {
		t.Errorf("Status = %q, want Charging", info.Status)
	}
	if !info.ACOnline {
		t.Error("expected ACOnline = true")
	}
	if got, want := info.VoltageV, 12.115; abs(got-want) > 0.001 {
		t.Errorf("VoltageV = %v, want %v", got, want)
	}
	if got, want := info.PowerW, 22.198; abs(got-want) > 0.001 {
		t.Errorf("PowerW = %v, want %v", got, want)
	}
	// CurrentA derived from PowerW/VoltageV since CURRENT_NOW absent.
	wantA := 22.198 / 12.115
	if abs(info.CurrentA-wantA) > 0.001 {
		t.Errorf("CurrentA = %v, want %v", info.CurrentA, wantA)
	}
	if info.ModelName != "HB9790T7ECW-32T" {
		t.Errorf("ModelName = %q", info.ModelName)
	}
	if info.SerialNumber != "5905" {
		t.Errorf("SerialNumber = %q", info.SerialNumber)
	}
	if info.CycleCount != 829 {
		t.Errorf("CycleCount = %v", info.CycleCount)
	}
	wantHealth := 51489000.0 / 82855000.0 * 100
	if abs(info.HealthPct-wantHealth) > 0.01 {
		t.Errorf("HealthPct = %v, want %v", info.HealthPct, wantHealth)
	}
	if info.TimeRemaining <= 0 {
		t.Error("expected positive TimeRemaining while charging")
	}
}

func TestRead_ChargeVariant_Discharging(t *testing.T) {
	root := t.TempDir()
	sysfsRoot = root
	t.Cleanup(func() { sysfsRoot = "/sys/class/power_supply" })

	writeFixture(t, root, "BAT0", `POWER_SUPPLY_TYPE=Battery
POWER_SUPPLY_STATUS=Discharging
POWER_SUPPLY_PRESENT=1
POWER_SUPPLY_VOLTAGE_NOW=11800000
POWER_SUPPLY_CURRENT_NOW=1500000
POWER_SUPPLY_CHARGE_FULL_DESIGN=4400000
POWER_SUPPLY_CHARGE_FULL=4000000
POWER_SUPPLY_CHARGE_NOW=2000000
POWER_SUPPLY_CAPACITY=50
`)
	writeFixture(t, root, "AC0", `POWER_SUPPLY_TYPE=Mains
POWER_SUPPLY_ONLINE=0
`)

	info, err := Read()
	if err != nil {
		t.Fatal(err)
	}
	if info.ACOnline {
		t.Error("expected ACOnline = false")
	}
	if info.Status != "Discharging" {
		t.Errorf("Status = %q", info.Status)
	}
	wantPower := 11.8 * 1.5
	if abs(info.PowerW-wantPower) > 0.001 {
		t.Errorf("PowerW = %v, want %v (derived from V*A)", info.PowerW, wantPower)
	}
	if info.TimeRemaining <= 0 {
		t.Error("expected positive TimeRemaining while discharging")
	}
	// sanity: ~1h20m at 2Ah/1.5A
	if info.TimeRemaining < 70*time.Minute || info.TimeRemaining > 90*time.Minute {
		t.Errorf("TimeRemaining = %v, out of expected range", info.TimeRemaining)
	}
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
