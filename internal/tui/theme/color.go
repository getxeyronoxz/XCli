package theme

import (
	"image/color"
	"os"
	"sync"

	"charm.land/lipgloss/v2"
)

// The terminal background must never be queried at import time.
// lipgloss.HasDarkBackground(os.Stdin, os.Stdout) writes an OSC 11 escape to
// stdout and blocks reading the reply; with no TTY on stdin/stdout that read
// never returns. Because the theme palettes are built by init() functions that
// call Adaptive, querying there would stall process startup permanently.
//
// So Adaptive returns a color that carries both values and resolves one when
// RGBA is called — at draw time, which is cheap and never blocks. The decision
// defaults to dark and is set by SetDarkBackground.
var (
	isDarkMu sync.RWMutex
	isDark   = true
)

// SetDarkBackground records whether the terminal has a dark background. The
// TUI calls this from tea.BackgroundColorMsg; main calls it once at startup.
func SetDarkBackground(dark bool) {
	isDarkMu.Lock()
	isDark = dark
	isDarkMu.Unlock()
}

// HasDarkBackground reports the cached decision without triggering a query.
func HasDarkBackground() bool {
	isDarkMu.RLock()
	defer isDarkMu.RUnlock()
	return isDark
}

// QueryDarkBackground is the one place a terminal query may happen, and it is
// opt-in: only main calls it, once the program is running and a TTY is
// actually attached. It is never called from init.
func QueryDarkBackground() bool {
	dark := lipgloss.HasDarkBackground(os.Stdin, os.Stdout)
	SetDarkBackground(dark)
	return dark
}

// adaptiveColor holds both branches and picks one per RGBA call, so the
// background can change without rebuilding the theme.
type adaptiveColorPair struct {
	light, dark color.Color
}

func (a adaptiveColorPair) RGBA() (r, g, b, alpha uint32) {
	if HasDarkBackground() {
		return a.dark.RGBA()
	}
	return a.light.RGBA()
}

// Adaptive returns a color that resolves to the light or dark value depending
// on the terminal background, replacing v1's lipgloss.AdaptiveColor literal.
func Adaptive(light, dark string) color.Color {
	return adaptiveColorPair{
		light: lipgloss.Color(light),
		dark:  lipgloss.Color(dark),
	}
}

// Complete returns the true-color value, replacing v1's
// lipgloss.CompleteColor struct literal.
func Complete(trueColor, ansi256, ansi string) color.Color {
	return lipgloss.Color(trueColor)
}
