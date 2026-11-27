package container

import (
	"fyne.io/fyne/v2"
	fynecontainer "fyne.io/fyne/v2/container"
	"fyne.io/x/fyne/layout"
)

// ResponsiveConfig holds the width ratio configuration of the objects of a
// responsive container. The zero value is ready to use: create one with
// new(ResponsiveConfig), configure the ratios with SetRatio and pass it to
// NewResponsive to create the container.
//
// The configuration can be changed after the container creation, the container
// is then refreshed automatically.
type ResponsiveConfig struct {
	layout    *layout.ResponsiveLayout
	container *fyne.Container
}

// SetRatio defines how much of the container width the object should take for each
// breakpoint, in this order: extra small, small, medium, large and extra large.
// Ratios must be greater than 0 and lower than or equal to 1.
//
// Missing ratios reuse the previous one, and the first ratio defaults to 1.
// For example, SetRatio(obj, HalfRatio) makes the object half of the container width
// at every breakpoint, while SetRatio(obj, FullRatio, HalfRatio) makes it full width
// for extra small and half width for larger sizes.
//
// Calling SetRatio again for the same object replaces its configuration.
func (conf *ResponsiveConfig) SetRatio(object fyne.CanvasObject, ratios ...Ratio) {
	conf.responsiveLayout().SetRatio(object, ratios...)
	if conf.container != nil {
		conf.container.Refresh()
	}
}

// Ratio returns the ratios configured for the object, or nil if the object has no
// configuration. The returned slice contains one ratio per breakpoint.
func (conf *ResponsiveConfig) Ratio(object fyne.CanvasObject) []Ratio {
	return conf.responsiveLayout().Ratio(object)
}

// responsiveLayout returns the layout used by the configuration, creating it on
// first use so that ratios can be configured before the container creation.
func (conf *ResponsiveConfig) responsiveLayout() *layout.ResponsiveLayout {
	if conf.layout == nil {
		conf.layout = layout.NewResponsiveLayout()
	}
	return conf.layout
}

// NewResponsive returns a container with a responsive layout. The objects are laid
// out with the full container width unless a ratio is configured for them with the
// given ResponsiveConfig. Pass nil to keep every object at the full width.
//
// Ratios are expressed for the following breakpoints, in this order:
//
//   - extra small: up to 576px
//   - small: up to 768px
//   - medium: up to 992px
//   - large: up to 1200px
//   - extra large: above 1200px
//
// Example:
//
//	label := widget.NewLabel("Hello World")
//	button := widget.NewButton("Click me", nil)
//
//	config := new(ResponsiveConfig)
//	config.SetRatio(label, FullRatio, HalfRatio) // 100% for extra small, 50% above
//
//	ctn := NewResponsive(config, label, button)
//
// Objects added afterwards with the usual Add method use the full container width
// until a ratio is configured for them:
//
//	entry := widget.NewEntry()
//	ctn.Add(entry)
//	config.SetRatio(entry, FullRatio)
func NewResponsive(config *ResponsiveConfig, objects ...fyne.CanvasObject) *fyne.Container {
	if config == nil {
		config = new(ResponsiveConfig)
	}
	config.container = fynecontainer.New(config.responsiveLayout(), objects...)
	return config.container
}
