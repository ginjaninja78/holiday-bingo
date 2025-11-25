package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"holidaybingo/pkg/config"
	"holidaybingo/pkg/logging"
)

// simple health & bootstrap server; future: game, assets, verify endpoints.
func main() {
	// initialize logging
	if err := logging.Init("logs/app.log", logging.LevelInfo); err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	cfg := config.Default()
	logging.Info("server", "startup", map[string]interface{}{"version": cfg.Version})

	mux := http.NewServeMux()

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

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	logging.Info("server", "listen", map[string]interface{}{"port": port})
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		logging.Error("server", "fatal", map[string]interface{}{"error": err.Error()})
	}
}
