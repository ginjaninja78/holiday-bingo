package game

import (
	"math/rand"
	"sync"
	"time"
	"holidaybingo/pkg/assets"
	"holidaybingo/pkg/logging"
)

// GameState manages the image sequence and current index.
type GameState struct {
	mu        sync.RWMutex
	images    []assets.Image
	current   int
	active    bool
	shuffled  bool
}

// New creates a GameState from a manifest.
func New(man assets.Manifest) *GameState {
	gs := &GameState{images: make([]assets.Image, len(man.Images))}
	copy(gs.images, man.Images)
	return gs
}

// Start shuffles and activates the game.
func (g *GameState) Start() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.images) == 0 {
		logging.Error("game", "start-empty", nil)
		return
	}
	rand.Seed(time.Now().UnixNano())
	for i := len(g.images)-1; i>0; i-- {
		j := rand.Intn(i+1)
		g.images[i], g.images[j] = g.images[j], g.images[i]
	}
	g.current = 0
	g.active = true
	g.shuffled = true
	logging.Info("game", "started", map[string]interface{}{"count": len(g.images)})
}

// Next returns next image name; wraps when reaching end.
func (g *GameState) Next() (assets.Image, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.active || len(g.images)==0 {
		return assets.Image{}, false
	}
	if g.current >= len(g.images) { g.current = 0 }
	img := g.images[g.current]
	g.current++
	logging.Info("game", "image-next", map[string]interface{}{"index": g.current})
	return img, true
}
