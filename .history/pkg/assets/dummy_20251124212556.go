package assets

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

// GenerateDummyImage creates a simple colored square image
func GenerateDummyImage(dir, name string) error {
	// Create a 400x400 image
	img := image.NewRGBA(image.Rect(0, 0, 400, 400))
	
	// Generate color based on name hash
	h := 0
	for _, c := range name {
		h += int(c)
	}
	
	c := color.RGBA{
		R: uint8((h * 13) % 255),
		G: uint8((h * 27) % 255),
		B: uint8((h * 41) % 255),
		A: 255,
	}
	
	for y := 0; y < 400; y++ {
		for x := 0; x < 400; x++ {
			img.Set(x, y, c)
		}
	}
	
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		return err
	}
	defer f.Close()
	
	return png.Encode(f, img)
}
