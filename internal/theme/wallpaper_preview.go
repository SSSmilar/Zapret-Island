package theme

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"os"

	"golang.org/x/image/draw"
)

const wallpaperPreviewMaxWidth = 960

// BuildWallpaperDataURL downscales img to at most maxWidth pixels wide (preserving aspect ratio)
// and encodes it as a JPEG data URL suitable for the Liquid Glass backdrop layer.
func BuildWallpaperDataURL(img image.Image, maxWidth int) (string, error) {
	if img == nil {
		return "", fmt.Errorf("nil image")
	}
	if maxWidth <= 0 {
		maxWidth = wallpaperPreviewMaxWidth
	}
	b := img.Bounds()
	srcW := b.Dx()
	srcH := b.Dy()
	if srcW <= 0 || srcH <= 0 {
		return "", fmt.Errorf("empty image bounds")
	}

	var target image.Image = img
	if srcW > maxWidth {
		dstW := maxWidth
		dstH := int(float64(srcH) * float64(dstW) / float64(srcW))
		if dstH < 1 {
			dstH = 1
		}
		dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
		draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
		target = dst
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, target, &jpeg.Options{Quality: 82}); err != nil {
		return "", fmt.Errorf("encode wallpaper jpeg: %w", err)
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// GetBlurredWallpaper loads the active Windows desktop wallpaper, downscales it to ~960px wide,
// and returns it as a cached JPEG data URL.
func (r *Resolver) GetBlurredWallpaper() (string, error) {
	path, err := GetWallpaperPath()
	if err != nil || path == "" {
		return "", err
	}
	stat, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	modTime := stat.ModTime()

	r.mu.Lock()
	if r.wpPreviewData != "" && r.wpPreviewPath == path && r.wpPreviewMod.Equal(modTime) {
		cached := r.wpPreviewData
		r.mu.Unlock()
		return cached, nil
	}
	r.mu.Unlock()

	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return "", fmt.Errorf("decode wallpaper %q: %w", path, err)
	}

	dataURL, err := BuildWallpaperDataURL(img, wallpaperPreviewMaxWidth)
	if err != nil {
		return "", err
	}

	r.mu.Lock()
	r.wpPreviewPath = path
	r.wpPreviewMod = modTime
	r.wpPreviewData = dataURL
	r.mu.Unlock()
	return dataURL, nil
}
