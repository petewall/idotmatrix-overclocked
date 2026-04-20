package main

import (
	"fmt"
	"image"

	xdraw "golang.org/x/image/draw"
)

// Fit modes controlling how source images are sized to the square display.
const (
	fitResize  = "resize"  // stretch to fit, ignoring aspect ratio
	fitContain = "contain" // preserve aspect, letterbox remaining area with black
	fitCrop    = "crop"    // preserve aspect, fill by center-cropping source
)

// validateFitMode returns an error if the mode is not one of the known values.
func validateFitMode(mode string) error {
	switch mode {
	case fitResize, fitContain, fitCrop:
		return nil
	}
	return fmt.Errorf("invalid fit mode %q (want %s, %s, or %s)", mode, fitResize, fitContain, fitCrop)
}

// fitRects computes the source sub-rect and destination sub-rect for scaling
// an image of size srcW x srcH into a square display of side `display`, using
// the given fit mode. The remaining destination area (outside dstRect) should
// be filled with the caller's background color.
func fitRects(srcW, srcH, display int, mode string) (srcRect, dstRect image.Rectangle) {
	full := image.Rect(0, 0, display, display)
	switch mode {
	case fitContain:
		// Preserve aspect; letterbox remaining area with background.
		if srcW >= srcH {
			dstH := display * srcH / srcW
			yOff := (display - dstH) / 2
			return image.Rect(0, 0, srcW, srcH), image.Rect(0, yOff, display, yOff+dstH)
		}
		dstW := display * srcW / srcH
		xOff := (display - dstW) / 2
		return image.Rect(0, 0, srcW, srcH), image.Rect(xOff, 0, xOff+dstW, display)
	case fitCrop:
		// Preserve aspect; center-crop source to square before scaling.
		if srcW > srcH {
			xOff := (srcW - srcH) / 2
			return image.Rect(xOff, 0, xOff+srcH, srcH), full
		}
		yOff := (srcH - srcW) / 2
		return image.Rect(0, yOff, srcW, yOff+srcW), full
	default: // fitResize
		return image.Rect(0, 0, srcW, srcH), full
	}
}

// Scaler is the resampling algorithm used for fit operations. CatmullRom gives
// good quality for downsampling to small displays.
var fitScaler = xdraw.CatmullRom
