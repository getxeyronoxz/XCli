package theme

import "testing"

func TestAdaptivePicksBranchForBackground(t *testing.T) {
	light := Adaptive("#ffffff", "#000000")

	SetDarkBackground(true)
	if r, g, b, _ := light.RGBA(); r != 0 || g != 0 || b != 0 {
		t.Errorf("dark background: got rgb(%d,%d,%d), want black", r, g, b)
	}

	SetDarkBackground(false)
	if r, g, b, _ := light.RGBA(); r != 0xffff || g != 0xffff || b != 0xffff {
		t.Errorf("light background: got rgb(%d,%d,%d), want white", r, g, b)
	}

	// Pick a third color to prove the same value flips without rebuilding it.
	amber := Adaptive("#000000", "#ffcc00")
	SetDarkBackground(true)
	if r, g, b, _ := amber.RGBA(); r>>8 != 0xff || g>>8 != 0xcc || b != 0 {
		t.Errorf("amber on dark: got rgb(%d,%d,%d), want rgb(255,204,0)", r>>8, g>>8, b>>8)
	}
	SetDarkBackground(false)
	if r, g, b, _ := amber.RGBA(); r != 0 || g != 0 || b != 0 {
		t.Errorf("amber on light: got rgb(%d,%d,%d), want black", r, g, b)
	}

	SetDarkBackground(true)
}

// Regression test for the lipgloss/v2/compat init() deadlock: any import that
// eagerly queries the terminal background at package-init time hangs forever
// when there is no TTY. A test binary has no TTY, so if this file ever loads
// such a package the whole run times out instead of failing cleanly.
func TestAdaptiveDoesNotQueryTerminalAtInit(t *testing.T) {
	if HasDarkBackground() != true {
		// The package default must stay "dark" rather than resolving through
		// an OSC 11 round trip, so importing the package is always safe.
		t.Errorf("expected dark-background default, got light")
	}
}

func TestCompleteIgnoresFallbacks(t *testing.T) {
	c := Complete("#112233", "#445566", "#778899")
	r, g, b, _ := c.RGBA()
	if r>>8 != 0x11 || g>>8 != 0x22 || b>>8 != 0x33 {
		t.Errorf("Complete returned rgb(%d,%d,%d), want #112233", r>>8, g>>8, b>>8)
	}
}
