package theme

import (
	"image/color"
	"math"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

var (
	accentLock      sync.RWMutex
	accentValue     color.Color
	accentCallbacks []func(color.Color)
)

// AccentColor returns the accent color provided by the desktop, or nil when the
// desktop does not provide one. In that case the theme uses the default Adwaita
// blue.
func AccentColor() color.Color {
	accentLock.RLock()
	defer accentLock.RUnlock()
	return accentValue
}

// OnAccentChanged registers a function called each time the accent color
// changes. The function is called from the goroutine that detected the change,
// so use fyne.Do before touching the UI.
func OnAccentChanged(callback func(color.Color)) {
	accentLock.Lock()
	accentCallbacks = append(accentCallbacks, callback)
	accentLock.Unlock()
}

// setAccentColor stores the accent color, calls the registered callbacks and
// refreshes the running application when refresh is true.
func setAccentColor(c color.Color, refresh bool) {
	accentLock.Lock()
	accentValue = c
	callbacks := append([]func(color.Color){}, accentCallbacks...)
	accentLock.Unlock()

	for _, callback := range callbacks {
		callback(c)
	}

	if !refresh {
		return
	}
	app := fyne.CurrentApp()
	if app == nil {
		return
	}
	fyne.Do(func() {
		// setting the current theme again makes Fyne redraw everything
		app.Settings().SetTheme(app.Settings().Theme())
	})
}

// accentColorFor returns the color derived from the accent color for a theme
// color name, or nil when the name does not depend on the accent.
func accentColorFor(name fyne.ThemeColorName) color.Color {
	accent := AccentColor()
	if accent == nil {
		return nil
	}

	switch name {
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return accent
	case theme.ColorNameFocus:
		return withAlpha(accent, 0x80)
	case theme.ColorNameSelection:
		return withAlpha(accent, 0x40)
	case theme.ColorNameForegroundOnPrimary:
		// dark accents like blue, red or green use a white text, only the light
		// ones like yellow need a black text
		if luminance(accent) > 0.5 {
			return color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff}
		}
		return color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	}
	return nil
}

// withAlpha returns the color with the given alpha channel.
func withAlpha(c color.Color, alpha uint8) color.Color {
	r, g, b, _ := c.RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: alpha}
}

// luminance returns the relative luminance of the color, as defined by WCAG.
func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	channels := []uint32{r >> 8, g >> 8, b >> 8}
	weights := []float64{0.2126, 0.7152, 0.0722}

	var result float64
	for i, value := range channels {
		channel := float64(value) / 255
		if channel <= 0.03928 {
			channel = channel / 12.92
		} else {
			channel = math.Pow((channel+0.055)/1.055, 2.4)
		}
		result += channel * weights[i]
	}
	return result
}
