package theme

import (
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"image/color"
	"io/fs"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// primaryColorValues are the color names defined in an internal Fyne package, so
// they are not literals in the theme package and can not be read from the source.
var primaryColorValues = []string{"red", "orange", "yellow", "green", "blue", "purple", "brown", "gray"}

// iconsNotInAdwaita lists the icons Fyne needs but that the Adwaita icon theme
// does not provide. Fyne falls back to its own icons for them.
var iconsNotInAdwaita = map[fyne.ThemeIconName]string{
	theme.IconNameColorAchromatic: "no equivalent in Adwaita",
	theme.IconNameColorChromatic:  "no equivalent in Adwaita",
	theme.IconNameLogin:           "Adwaita only provides a logout icon",
}

// colorsNotInAdwaita lists the colors that can not be computed from the Adwaita
// stylesheet. Fyne falls back to its own colors for them.
var colorsNotInAdwaita = map[fyne.ThemeColorName]string{
	// Adwaita only draws a scrollbar thumb, without a track behind it.
	theme.ColorNameScrollBarBackground: "no track in Adwaita",
}

func TestAdwaitaColorsCoverage(t *testing.T) {
	values := fyneThemeConstants(t, "ColorName")
	values = append(values, primaryColorValues...)

	for _, value := range values {
		name := fyne.ThemeColorName(value)
		if _, ok := colorsNotInAdwaita[name]; ok {
			continue
		}
		if _, ok := adwaitaLightScheme[name]; !ok {
			t.Errorf("color %q is not in the light scheme", value)
		}
		if _, ok := adwaitaDarkScheme[name]; !ok {
			t.Errorf("color %q is not in the dark scheme", value)
		}
	}
}

func TestAdwaitaColorsAreValid(t *testing.T) {
	schemes := map[string]map[fyne.ThemeColorName]color.Color{
		"light": adwaitaLightScheme,
		"dark":  adwaitaDarkScheme,
	}

	for name, scheme := range schemes {
		for colorName, c := range scheme {
			_, _, _, alpha := c.RGBA()
			if alpha == 0 {
				t.Errorf("%s color %q is fully transparent", name, colorName)
			}
		}
	}
}

func TestAdwaitaIconsCoverage(t *testing.T) {
	values := fyneThemeConstants(t, "IconName")

	for _, value := range values {
		name := fyne.ThemeIconName(value)
		if _, ok := iconsNotInAdwaita[name]; ok {
			continue
		}
		if _, ok := adwaitaIcons[name]; !ok {
			t.Errorf("icon %q has no Adwaita equivalent", value)
		}
	}
}

func TestAdwaitaIconsRender(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	names := make([]string, 0, len(adwaitaIcons))
	for name := range adwaitaIcons {
		names = append(names, string(name))
	}
	sort.Strings(names)

	for _, name := range names {
		res := adwaitaIcons[fyne.ThemeIconName(name)]

		icon := canvas.NewImageFromResource(res)
		icon.SetMinSize(fyne.NewSize(32, 32))
		icon.Resize(fyne.NewSize(32, 32))

		win := test.NewWindow(icon)
		win.Resize(fyne.NewSize(48, 48))
		win.Show()
		shot := win.Canvas().Capture()
		win.Close()

		if countPaintedPixels(shot) == 0 {
			t.Errorf("icon %q is empty, the SVG could not be loaded", name)
		}
	}
}

func TestAdwaitaThemeFallbacks(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	adwaita := AdwaitaTheme()
	if adwaita.Font(fyne.TextStyle{}) == nil {
		t.Error("no font returned")
	}
	if adwaita.Size(theme.SizeNameText) <= 0 {
		t.Error("no text size returned")
	}

	// unknown names are delegated to the default theme, they must not panic
	_ = adwaita.Icon("unknown icon")
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		_ = adwaita.Color("unknown color", variant)
	}
}

// fyneThemeConstants returns the values of the fyne theme constants that start
// with the given prefix. The fyne source is read to catch the names added by a
// Fyne update.
func fyneThemeConstants(t *testing.T, prefix string) []string {
	t.Helper()

	output, err := exec.Command("go", "list", "-f", "{{.Dir}}", "fyne.io/fyne/v2/theme").Output()
	if err != nil {
		t.Skipf("cannot find the fyne theme package: %v", err)
	}
	dir := strings.TrimSpace(string(output))

	values := []string{}
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(info fs.FileInfo) bool {
		return strings.HasSuffix(info.Name(), ".go") && !strings.HasSuffix(info.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("cannot parse the fyne theme package: %v", err)
	}

	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			ast.Inspect(file, func(node ast.Node) bool {
				spec, ok := node.(*ast.ValueSpec)
				if !ok {
					return true
				}
				for i, name := range spec.Names {
					if !strings.HasPrefix(name.Name, prefix) || i >= len(spec.Values) {
						continue
					}
					literal, ok := spec.Values[i].(*ast.BasicLit)
					if !ok || literal.Kind != token.STRING {
						continue
					}
					value, err := strconv.Unquote(literal.Value)
					if err != nil {
						t.Fatalf("invalid constant value for %s: %v", name.Name, err)
					}
					values = append(values, value)
				}
				return true
			})
		}
	}

	if len(values) == 0 {
		t.Fatalf("no constant with prefix %q found in %s", prefix, dir)
	}
	sort.Strings(values)
	return values
}

// countPaintedPixels returns the number of pixels that are not the background
// color, taken from the top left corner.
func countPaintedPixels(img image.Image) int {
	bounds := img.Bounds()
	background := rgbaAt(img, bounds.Min.X, bounds.Min.Y)
	count := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if rgbaAt(img, x, y) != background {
				count++
			}
		}
	}
	return count
}

func rgbaAt(img image.Image, x, y int) color.RGBA {
	r, g, b, a := img.At(x, y).RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}

func TestAdwaitaExtraColors(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	adwaita := AdwaitaTheme()

	names := []fyne.ThemeColorName{ColorNameSidebar, ColorNameSidebarSelection, ColorNameCard}
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		for _, name := range names {
			if _, _, _, alpha := adwaita.Color(name, variant).RGBA(); alpha == 0 {
				t.Errorf("%v color %q is fully transparent", variant, name)
			}
		}

		if _, _, _, alpha := adwaita.Color(theme.ColorNameScrollBarBackground, variant).RGBA(); alpha != 0 {
			t.Errorf("%v scrollbar background is not transparent", variant)
		}
	}
}

func TestAccentColorIgnoredByDefault(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	red := color.NRGBA{R: 0xe6, G: 0x2d, B: 0x42, A: 0xff}
	setAccentColor(red, false)
	defer setAccentColor(nil, false)

	adwaita := AdwaitaTheme()
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		if c := adwaita.Color(theme.ColorNamePrimary, variant); c == red {
			t.Errorf("default Adwaita theme followed the accent color %v", c)
		}
	}
}

func TestAccentColorOverride(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	adwaita := AdwaitaTheme(WithPortalAccentColor())

	red := color.NRGBA{R: 0xe6, G: 0x2d, B: 0x42, A: 0xff}
	setAccentColor(red, false)
	defer setAccentColor(nil, false)
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		if c := adwaita.Color(theme.ColorNamePrimary, variant); c != red {
			t.Errorf("primary color is %v, want %v", c, red)
		}
		// red is dark, the foreground on it must be white
		white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
		if c := adwaita.Color(theme.ColorNameForegroundOnPrimary, variant); c != white {
			t.Errorf("foreground on primary is %v, want white", c)
		}
	}
}

func TestAccentColorContrast(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	adwaita := AdwaitaTheme(WithPortalAccentColor())

	// a light accent needs a black foreground
	yellow := color.NRGBA{R: 0xf6, G: 0xd3, B: 0x2d, A: 0xff}
	setAccentColor(yellow, false)
	defer setAccentColor(nil, false)

	black := color.NRGBA{A: 0xff}
	if c := adwaita.Color(theme.ColorNameForegroundOnPrimary, theme.VariantLight); c != black {
		t.Errorf("foreground on a light accent is %v, want black", c)
	}
}

func TestAccentColorSelection(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	adwaita := AdwaitaTheme(WithPortalAccentColor())

	red := color.NRGBA{R: 0xe6, G: 0x2d, B: 0x42, A: 0xff}
	setAccentColor(red, false)
	defer setAccentColor(nil, false)

	c := color.NRGBAModel.Convert(adwaita.Color(theme.ColorNameSelection, theme.VariantDark)).(color.NRGBA)
	want := color.NRGBA{R: 0xe6, G: 0x2d, B: 0x42, A: 0x40}
	if c != want {
		t.Errorf("selection color is %v, want %v", c, want)
	}
}
