package theme

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"

	_ "golang.org/x/image/bmp"
)

const (
	sampleGridTarget = 96
	hueBuckets       = 36
)

// ExtractAccentFromFile decodes an image file (JPG/PNG/BMP or extensionless TranscodedWallpaper)
// and extracts the dominant saturated accent color.
func ExtractAccentFromFile(path string) (RGB, error) {
	f, err := os.Open(path)
	if err != nil {
		return RGB{}, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return RGB{}, fmt.Errorf("decode wallpaper %q: %w", path, err)
	}

	accent, ok := ExtractAccent(img)
	if !ok {
		return RGB{}, fmt.Errorf("wallpaper %q has insufficient chromatic pixels", path)
	}
	return accent, nil
}

// ExtractAccent downscales sampling to a ~96x96 grid in memory, filters out dark/gray/near-white
// pixels, picks the dominant hue bucket weighted by saturation*value, and normalizes brightness.
func ExtractAccent(img image.Image) (RGB, bool) {
	if img == nil {
		return RGB{}, false
	}
	b := img.Bounds()
	w := b.Dx()
	h := b.Dy()
	if w <= 0 || h <= 0 {
		return RGB{}, false
	}

	stepX := w / sampleGridTarget
	if stepX < 1 {
		stepX = 1
	}
	stepY := h / sampleGridTarget
	if stepY < 1 {
		stepY = 1
	}

	type bucket struct {
		weight float64
		sumR   float64
		sumG   float64
		sumB   float64
	}
	var buckets [hueBuckets]bucket
	totalSamples := 0
	qualified := 0

	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			totalSamples++
			cr, cg, cb, ca := img.At(x, y).RGBA()
			if ca == 0 {
				continue
			}
			r := float64(cr>>8) / 255.0
			g := float64(cg>>8) / 255.0
			bl := float64(cb>>8) / 255.0

			hue, sat, val := rgbToHSV(r, g, bl)
			if val < 0.22 || sat < 0.28 || (val > 0.95 && sat < 0.35) {
				continue
			}

			qualified++
			weight := sat * val
			idx := int(hue / (360.0 / float64(hueBuckets)))
			if idx >= hueBuckets {
				idx = hueBuckets - 1
			}
			if idx < 0 {
				idx = 0
			}
			buckets[idx].weight += weight
			buckets[idx].sumR += r * weight
			buckets[idx].sumG += g * weight
			buckets[idx].sumB += bl * weight
		}
	}

	if totalSamples == 0 || float64(qualified)/float64(totalSamples) < 0.015 {
		return RGB{}, false
	}

	bestIdx := -1
	bestWeight := 0.0
	for i := range buckets {
		if buckets[i].weight > bestWeight {
			bestWeight = buckets[i].weight
			bestIdx = i
		}
	}
	if bestIdx < 0 || bestWeight <= 0 {
		return RGB{}, false
	}

	avgR := buckets[bestIdx].sumR / bestWeight
	avgG := buckets[bestIdx].sumG / bestWeight
	avgB := buckets[bestIdx].sumB / bestWeight

	// Normalize via HSL so the accent stays vibrant and readable against dark glass.
	hDeg, sHSL, lHSL := rgbToHSL(avgR, avgG, avgB)
	if sHSL < 0.55 {
		sHSL = 0.55
	}
	if lHSL < 0.45 {
		lHSL = 0.45
	} else if lHSL > 0.62 {
		lHSL = 0.62
	}

	nr, ng, nb := hslToRGB(hDeg, sHSL, lHSL)
	return RGB{
		R: clampByte(nr * 255.0),
		G: clampByte(ng * 255.0),
		B: clampByte(nb * 255.0),
	}, true
}

func rgbToHSV(r, g, b float64) (h, s, v float64) {
	maxC := math.Max(r, math.Max(g, b))
	minC := math.Min(r, math.Min(g, b))
	delta := maxC - minC

	v = maxC
	if maxC > 0 {
		s = delta / maxC
	}
	if delta == 0 {
		return 0, s, v
	}

	switch maxC {
	case r:
		h = 60 * math.Mod((g-b)/delta, 6)
	case g:
		h = 60 * ((b-r)/delta + 2)
	case b:
		h = 60 * ((r-g)/delta + 4)
	}
	if h < 0 {
		h += 360
	}
	return h, s, v
}

func rgbToHSL(r, g, b float64) (h, s, l float64) {
	maxC := math.Max(r, math.Max(g, b))
	minC := math.Min(r, math.Min(g, b))
	delta := maxC - minC
	l = (maxC + minC) / 2.0

	if delta == 0 {
		return 0, 0, l
	}

	if l < 0.5 {
		s = delta / (maxC + minC)
	} else {
		s = delta / (2.0 - maxC - minC)
	}

	switch maxC {
	case r:
		h = 60 * math.Mod((g-b)/delta, 6)
	case g:
		h = 60 * ((b-r)/delta + 2)
	case b:
		h = 60 * ((r-g)/delta + 4)
	}
	if h < 0 {
		h += 360
	}
	return h, s, l
}

func hslToRGB(h, s, l float64) (r, g, b float64) {
	c := (1.0 - math.Abs(2.0*l-1.0)) * s
	x := c * (1.0 - math.Abs(math.Mod(h/60.0, 2.0)-1.0))
	m := l - c/2.0

	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return r + m, g + m, b + m
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}
