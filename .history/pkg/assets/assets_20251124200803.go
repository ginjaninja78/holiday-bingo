package assets

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Image represents a discovered asset.
type Image struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Manifest holds cached image list.
type Manifest struct {
	Images []Image `json:"images"`
}

// Load scans a directory for supported image files.
func Load(dir string) (Manifest, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Manifest{}, fmt.Errorf("assets: read dir: %w", err)
	}
	m := Manifest{Images: make([]Image, 0, len(entries))}
	for _, e := range entries {
		if e.IsDir() { continue }
		name := e.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext == ".png" || ext == ".jpg" || ext == ".jpeg" {
			m.Images = append(m.Images, Image{Name: name, Path: filepath.Join(dir, name)})
		}
	}
	return m, nil
}

// Count returns number of images.
func (m Manifest) Count() int { return len(m.Images) }
