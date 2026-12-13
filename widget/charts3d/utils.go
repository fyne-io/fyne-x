package charts3d

import (
	"image"

	"fyne.io/fyne/v2"
	"github.com/srwiley/rasterx"
)

// rasterCache reuses the raster image and the scanner between two draws.
type rasterCache struct {
	img     *image.RGBA
	scanner *rasterx.ScannerGV
}

// scannerFor returns a cleared scanner for the given size.
func (c *rasterCache) scannerFor(w, h int) *rasterx.ScannerGV {
	if c.img == nil || c.img.Bounds().Dx() != w || c.img.Bounds().Dy() != h {
		c.img = image.NewRGBA(image.Rect(0, 0, w, h))
		c.scanner = rasterx.NewScannerGV(w, h, c.img, c.img.Bounds())
		return c.scanner
	}
	for i := range c.img.Pix {
		c.img.Pix[i] = 0
	}
	return c.scanner
}

// image returns the image of the cache.
func (c *rasterCache) image() image.Image {
	if c.img == nil {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}
	return c.img
}

// scaling returns the scale of the canvas of the object. It returns 1 when the
// object is not drawn yet.
func scaling(o fyne.CanvasObject) float32 {
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		return 1
	}
	canvas := app.Driver().CanvasForObject(o)
	if canvas == nil {
		return 1
	}
	return canvas.Scale()
}
