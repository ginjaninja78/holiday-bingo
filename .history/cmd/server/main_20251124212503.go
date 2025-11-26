package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"holidaybingo/pkg/assets"
	"holidaybingo/pkg/config"
	"holidaybingo/pkg/game"
	"holidaybingo/pkg/logging"
	"holidaybingo/pkg/secrets"
	"holidaybingo/pkg/unsplash"
)

// simple health & bootstrap server; future: game, assets, verify endpoints.
func main() {
	fmt.Println("DEBUG: Starting main")
	// Load secrets first
	secrets.LoadEnv()
	fmt.Println("DEBUG: Secrets loaded")

	// initialize logging
	if err := logging.Init("logs/app.log", logging.LevelInfo); err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	fmt.Println("DEBUG: Logging initialized")

	cfg := config.Default()
	logging.Info("server", "startup", map[string]interface{}{"version": cfg.Version})

	mux := http.NewServeMux()

	// Ensure img directory exists
	fmt.Println("DEBUG: Checking img dir")
	if _, err := os.Stat("img"); os.IsNotExist(err) {
		_ = os.Mkdir("img", 0755)
	}

	// Load assets manifest and create game state (lazy start)
	fmt.Println("DEBUG: Loading assets")
	manifest, aerr := assets.Load("img")
	fmt.Printf("DEBUG: Assets loaded. Error: %v, Count: %d\n", aerr, manifest.Count())

	// Auto-seed if empty
	if aerr == nil && manifest.Count() == 0 {
		logging.Info("assets", "seeding", map[string]interface{}{"message": "No images found, attempting to seed from Unsplash"})
		if os.Getenv("UNSPLASH_API_KEY") != "" {
			go func() {
				for i := 0; i < 5; i++ {
					data, err := unsplash.GetPhoto()
					if err != nil {
						logging.Error("assets", "seed-fetch-failed", map[string]interface{}{"error": err.Error()})
						break
					}
					if err := unsplash.SavePhoto(data); err != nil {
						logging.Error("assets", "seed-save-failed", map[string]interface{}{"error": err.Error()})
					} else {
						logging.Info("assets", "seeded-image", map[string]interface{}{"count": i + 1})
					}
					time.Sleep(1 * time.Second)
				}
				// Reload manifest (this is racey but better than blocking)
				// Ideally we'd update the game state safely.
			}()
		} else {
			logging.Error("assets", "seed-failed", map[string]interface{}{"error": "UNSPLASH_API_KEY not set"})
		}
	}

	if aerr != nil {
		logging.Error("assets", "load-failed", map[string]interface{}{"error": aerr.Error()})
	} else {
		logging.Info("assets", "loaded", map[string]interface{}{"count": manifest.Count()})
	}
	gs := game.New(manifest)

	// Serve static files from ui/ directory
	fs := http.FileServer(http.Dir("ui"))
	mux.Handle("/", fs)

	// Serve images from img/ directory
	imgFs := http.FileServer(http.Dir("img"))
	mux.Handle("/img/", http.StripPrefix("/img/", imgFs))

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		resp := map[string]string{"status": "ok"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
		logging.Info("server", "health", logging.With(nil, "duration_ms", time.Since(start).Milliseconds()))
	})

	mux.HandleFunc("/config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cfg)
		logging.Info("server", "config-served", map[string]interface{}{"method": r.Method})
	})

	mux.HandleFunc("/game/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		gs.Start()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"status": "started"})
	})

	mux.HandleFunc("/game/next", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		img, ok := gs.Next()
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"error": "Game not active or no images available. Please ensure images exist in img/ directory."})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(img)
	})

	// Try ports 8080-8090
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	var err error
	for i := 0; i < 10; i++ {
        fmt.Printf("DEBUG: Attempting port %s\n", port)
		logging.Info("server", "listen-attempt", map[string]interface{}{"port": port})
		err = http.ListenAndServe(":"+port, mux)
        fmt.Printf("DEBUG: ListenAndServe returned: %v\n", err)
		if err != nil {
			logging.Error("server", "listen-failed", map[string]interface{}{"port": port, "error": err.Error()})
			// increment port
			p := 8080 + i + 1
			port = fmt.Sprintf("%d", p)
		} else {
			break
		}
	}

	if err != nil {
		logging.Error("server", "fatal", map[string]interface{}{"error": "Could not find open port"})
		os.Exit(1)
	}
}
