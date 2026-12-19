package charts

import (
	"image"

	"fyne.io/fyne/v2"
	"github.com/srwiley/rasterx"
)

// rasterCache reuses the raster image and the scanner between two draws, so a
// refresh does not allocate a new image each time.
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

// createStroker returns a rasterx.Stroker for a given scanner.
func createStroker(scanner *rasterx.ScannerGV) *rasterx.Stroker {
	w, h := scanner.Dest.Bounds().Dx(), scanner.Dest.Bounds().Dy()
	stroker := rasterx.NewStroker(w, h, scanner)
	return stroker
}

// createFiller creates a rasterx.Filler for a given scanner.
func createFiller(scanner *rasterx.ScannerGV) *rasterx.Filler {
	w, h := scanner.Dest.Bounds().Dx(), scanner.Dest.Bounds().Dy()
	filler := rasterx.NewFiller(w, h, scanner)
	return filler
}

// scaling returns the scale factor applied by the canvas of the object.
func scaling(o fyne.CanvasObject) float32 {
	if fyne.CurrentApp().Driver() == nil ||
		fyne.CurrentApp().Driver().CanvasForObject(o) == nil {
		return 1
	}
	return fyne.CurrentApp().Driver().CanvasForObject(o).Scale()
}
