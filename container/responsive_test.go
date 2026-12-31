package container

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/stretchr/testify/assert"
)

// Check if a simple object fills 100% of the container by default.
func TestResponsive_DefaultFullWidth(t *testing.T) {
	label := widget.NewLabel("Hello World")

	responsive := NewResponsive(nil, label)
	win := test.NewWindow(responsive)
	defer win.Close()
	win.Resize(fyne.NewSize(320, 480))

	assert.Equal(t, float32(320)-2*theme.Padding(), label.Size().Width)
}

// Check if a simple object is responsive to the configured ratios.
func TestResponsive_Responsive(t *testing.T) {
	label1 := widget.NewLabel("Hello World")
	label2 := widget.NewLabel("Hello World")

	// 100% for extra small and small, 50% for medium and above
	config := new(ResponsiveConfig)
	config.SetRatios(label1, RatioFull, RatioFull, RatioHalf)
	config.SetRatios(label2, RatioFull, RatioFull, RatioHalf)

	responsive := NewResponsive(config, label1, label2)
	win := test.NewWindow(responsive)
	defer win.Close()

	// extra small: the two labels take the full width, so they are on separate lines
	win.Resize(fyne.NewSize(320, 480))
	assert.Equal(t, float32(320)-2*theme.Padding(), label1.Size().Width)
	assert.NotEqual(t, label1.Position().Y, label2.Position().Y)

	// medium: the two labels take 50% of the width, so they are on the same line
	win.Resize(fyne.NewSize(900, 480))
	size1 := label1.Size()
	size2 := label2.Size()
	assert.Equal(t, size1.Width, size2.Width)
	assert.Equal(t, label1.Position().Y, label2.Position().Y)
	assert.Equal(t, (float32(900)-3*theme.Padding())/2, size1.Width)
}

// Check that an object added after the container creation can be configured and
// that changing a ratio refreshes the container.
func TestResponsive_AddAfterCreation(t *testing.T) {
	label1 := widget.NewLabel("Hello World")
	label2 := widget.NewLabel("Hello World")

	config := new(ResponsiveConfig)
	responsive := NewResponsive(config, label1)
	responsive.Add(label2)

	win := test.NewWindow(responsive)
	defer win.Close()
	win.Resize(fyne.NewSize(900, 480))

	// label2 takes the full width until a ratio is configured
	assert.Equal(t, float32(900)-2*theme.Padding(), label2.Size().Width)

	config.SetRatios(label2, RatioHalf)
	assert.Equal(t, (float32(900)-2*theme.Padding())/2, label2.Size().Width)
}

// Check that a responsive container is rendered, the layout being applied to a real
// container. A wrapper type would not be painted by Fyne, as the paint walker only
// knows *fyne.Container and fyne.Widget.
func TestResponsive_Renders(t *testing.T) {
	label := widget.NewLabel("Hello World")
	config := new(ResponsiveConfig)
	responsive := NewResponsive(config, label)

	win := test.NewWindow(responsive)
	defer win.Close()
	win.Resize(fyne.NewSize(400, 300))
	win.Show()

	assert.Greater(t, countColors(win.Canvas().Capture()), 1, "the responsive container should be rendered")
}

func countColors(img image.Image) int {
	seen := make(map[uint32]struct{})
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			seen[(r>>8)<<24|(g>>8)<<16|(b>>8)<<8|(a>>8)] = struct{}{}
		}
	}
	return len(seen)
}

// Check that the predefined ratio helpers can be used as float32.
func TestResponsive_RatioConstants(t *testing.T) {
	var ratio float32 = RatioTwoThirds
	assert.Equal(t, float32(2.0/3.0), ratio)
	assert.Equal(t, float32(1), RatioFull)
	assert.Equal(t, float32(.5), RatioHalf)
	assert.Equal(t, float32(.25), RatioOneQuarter)
	assert.Equal(t, float32(.75), RatioThreeQuarters)
	assert.Equal(t, float32(.2), RatioOneFifth)
}
