package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

//go:generate go run ./adwaita_theme_generator.go

var _ fyne.Theme = (*Adwaita)(nil)

// Fyne has no theme color name for the Adwaita surfaces that are specific to a
// sidebar or a card. Widgets can use these names; themes that do not define
// them return a transparent color, so a fallback should be used in that case.
const (
	// ColorNameSidebar is the background color of a sidebar.
	ColorNameSidebar fyne.ThemeColorName = "sidebar"
	// ColorNameSidebarSelection is the background color of a selected sidebar row.
	ColorNameSidebarSelection fyne.ThemeColorName = "sidebarSelection"
	// ColorNameCard is the background color of a card.
	ColorNameCard fyne.ThemeColorName = "card"
)

// Adwaita is a theme that follows the Adwaita theme. It provides a light and dark theme + icons.
// See: https://gnome.pages.gitlab.gnome.org/libadwaita/doc/main/named-colors.html
type Adwaita struct {
	followAccent bool
}

// AdwaitaOption configures an Adwaita theme.
type AdwaitaOption func(*Adwaita)

// WithPortalAccentColor makes the theme follow the accent color provided by the
// desktop portal when it is available.
func WithPortalAccentColor() AdwaitaOption {
	return func(a *Adwaita) {
		a.followAccent = true
	}
}

// AdwaitaTheme returns a new Adwaita theme. By default it uses the fixed Adwaita
// palette; pass WithPortalAccentColor to follow the desktop accent color.
func AdwaitaTheme(opts ...AdwaitaOption) fyne.Theme {
	adwaita := &Adwaita{}
	for _, opt := range opts {
		if opt != nil {
			opt(adwaita)
		}
	}
	if adwaita.followAccent {
		watchAccentColor()
	}
	return adwaita
}

// Color returns the named color for the current theme.
func (a *Adwaita) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if a.followAccent {
		if c := accentColorFor(name); c != nil {
			return c
		}
	}

	// Adwaita draws scrollbars without a track, only the thumb is visible.
	if name == theme.ColorNameScrollBarBackground {
		return color.Transparent
	}

	switch variant {
	case theme.VariantLight:
		if c, ok := adwaitaLightScheme[name]; ok {
			return c
		}
	case theme.VariantDark:
		if c, ok := adwaitaDarkScheme[name]; ok {
			return c
		}
	}
	return theme.DefaultTheme().Color(name, variant)
}

// Font returns the named font for the current theme.
func (a *Adwaita) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

// Icon returns the named resource for the current theme.
func (a *Adwaita) Icon(name fyne.ThemeIconName) fyne.Resource {
	if icon, ok := adwaitaIcons[name]; ok {
		return icon
	}
	return theme.DefaultTheme().Icon(name)
}

// Size returns the size of the named resource for the current theme.
func (a *Adwaita) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
