//go:build !linux && !freebsd && !openbsd && !netbsd

package theme

// watchAccentColor does nothing on the platforms without the desktop portal.
func watchAccentColor() {}
