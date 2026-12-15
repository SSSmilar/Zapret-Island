package theme

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestExtractAccent_DominantSaturatedColor(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	// Fill mostly with gray (128,128,128) and dark pixels
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			if y < 100 {
				img.SetRGBA(x, y, color.RGBA{R: 128, G: 128, B: 128, A: 255})
			} else {
				img.SetRGBA(x, y, color.RGBA{R: 18, G: 18, B: 20, A: 255})
			}
		}
	}
	// Paint a 60x60 saturated red block (9% of pixels)
	for y := 70; y < 130; y++ {
		for x := 70; x < 130; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 220, G: 35, B: 45, A: 255})
		}
	}

	c, ok := ExtractAccent(img)
	if !ok {
		t.Fatalf("expected ExtractAccent to succeed")
	}
	if c.R <= c.G || c.R <= c.B {
		t.Fatalf("expected red-dominant accent, got %+v (%s)", c, c.Hex())
	}
}

func TestExtractAccent_AllGrayReturnsFalse(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 120, G: 120, B: 120, A: 255})
		}
	}
	if c, ok := ExtractAccent(img); ok {
		t.Fatalf("expected false for gray image, got %+v", c)
	}
}

func TestRGB_HexAndParseHex(t *testing.T) {
	orig := RGB{R: 56, G: 189, B: 248}
	hex := orig.Hex()
	if hex != "#38BDF8" {
		t.Fatalf("Hex() = %q, want #38BDF8", hex)
	}
	parsed, err := ParseHex(hex)
	if err != nil {
		t.Fatalf("ParseHex: %v", err)
	}
	if parsed != orig {
		t.Fatalf("ParseHex(%q) = %+v, want %+v", hex, parsed, orig)
	}
}

func TestABGRToRGB(t *testing.T) {
	// Windows ABGR: 0xFF_F8_BD_38 -> R=0x38 (56), G=0xBD (189), B=0xF8 (248)
	got := abgrToRGB(0xFFF8BD38)
	want := RGB{R: 56, G: 189, B: 248}
	if got != want {
		t.Fatalf("abgrToRGB = %+v, want %+v", got, want)
	}
}

func TestGetWallpaperPath_Smoke(t *testing.T) {
	p, err := GetWallpaperPath()
	if err != nil {
		t.Skipf("wallpaper path unavailable: %v", err)
	}
	if p == "" {
		t.Fatalf("empty wallpaper path without error")
	}
}

func TestBuildWallpaperDataURL(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	for y := 0; y < 1080; y += 10 {
		for x := 0; x < 1920; x += 10 {
			img.SetRGBA(x, y, color.RGBA{R: 40, G: 110, B: 200, A: 255})
		}
	}
	dataURL, err := BuildWallpaperDataURL(img, 960)
	if err != nil {
		t.Fatalf("BuildWallpaperDataURL: %v", err)
	}
	if !strings.HasPrefix(dataURL, "data:image/jpeg;base64,") {
		t.Fatalf("unexpected dataURL prefix: %.32s", dataURL)
	}
}
