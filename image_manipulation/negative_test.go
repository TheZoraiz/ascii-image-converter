package image_conversions

import (
	"image"
	"image/color"
	"testing"
)

func TestNegativePreservesTransparency(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 3, 1))
	img.SetNRGBA(1, 0, color.NRGBA{A: 128})
	img.SetNRGBA(2, 0, color.NRGBA{A: 255})
	pixels, err := ConvertToAsciiPixels(img, []int{3, 1}, 0, 0, false, false, false, false, false)
	if err != nil {
		t.Fatal(err)
	}
	chars, err := ConvertToAsciiChars(pixels, true, false, false, false, false, " .+@", [3]int{255, 255, 255})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{" ", "+", "@"} {
		if got := chars[0][i].Simple; got != want {
			t.Errorf("pixel %d: got %q, want %q", i, got, want)
		}
	}
	if got := chars[0][1].RgbValue; got != [3]uint32{128, 128, 128} {
		t.Errorf("half-transparent negative: got %v", got)
	}
}

func TestNegativeBrailleSkipsTransparentDots(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 4))
	img.SetNRGBA(1, 0, color.NRGBA{A: 255})
	pixels, err := ConvertToAsciiPixels(img, []int{1, 1}, 0, 0, false, false, false, true, false)
	if err != nil {
		t.Fatal(err)
	}
	chars, err := ConvertToBrailleChars(pixels, true, false, false, false, [3]int{255, 255, 255}, 128)
	if err != nil {
		t.Fatal(err)
	}
	if got := chars[0][0].Simple; got != "\u2808" {
		t.Errorf("got %q, want only the upper right dot", got)
	}
}
