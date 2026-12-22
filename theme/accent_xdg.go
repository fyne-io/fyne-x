//go:build linux || freebsd || openbsd || netbsd

package theme

import (
	"image/color"
	"math"
	"sync"

	"github.com/rymdport/portal/settings"
	"github.com/rymdport/portal/settings/appearance"
)

const (
	accentNamespace = "org.freedesktop.appearance"
	accentKey       = "accent-color"
)

var accentWatchOnce sync.Once

// watchAccentColor reads the accent color from the desktop portal and keeps it
// in sync with the desktop settings.
func watchAccentColor() {
	accentWatchOnce.Do(func() {
		if c, err := readAccentColor(); err == nil && c != nil {
			setAccentColor(c, false)
		}

		go func() {
			// the callback is called for every setting change, we only care
			// about the accent color
			_ = settings.OnSignalSettingChanged(func(changed settings.Changed) {
				if changed.Namespace != accentNamespace || changed.Key != accentKey {
					return
				}
				if c := accentFromValue(changed.Value); c != nil {
					setAccentColor(c, true)
				}
			})
		}()
	})
}

// readAccentColor reads the accent color from the desktop portal.
func readAccentColor() (*color.RGBA, error) {
	value, err := settings.ReadOne(accentNamespace, accentKey)
	if err != nil {
		return nil, err
	}

	c := accentFromValue(value)
	if c == nil {
		return nil, appearance.ErrNotSet
	}
	return c, nil
}

// accentFromValue converts the portal value to a color. The value is a list of
// three or four floats between 0 and 1, some desktops do not send the alpha.
func accentFromValue(value any) *color.RGBA {
	var values []float64
	switch v := value.(type) {
	case []float64:
		values = v
	case []any:
		for _, item := range v {
			f, ok := item.(float64)
			if !ok {
				return nil
			}
			values = append(values, f)
		}
	default:
		return nil
	}

	if len(values) < 3 {
		return nil
	}

	alpha := 1.0
	if len(values) > 3 {
		alpha = values[3]
	}
	return &color.RGBA{
		R: colorValue(values[0]),
		G: colorValue(values[1]),
		B: colorValue(values[2]),
		A: colorValue(alpha),
	}
}

// colorValue converts a portal component between 0 and 1 to a color channel.
func colorValue(value float64) uint8 {
	value = math.Max(0, math.Min(1, value))
	return uint8(math.Round(value * 255))
}
