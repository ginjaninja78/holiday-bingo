package config

// AppConfig holds runtime tunables. Extend gradually; keep fields stable for JSON.
// Provide a server endpoint /config to expose current values.
// In future load from file or env; placeholder defaults now.

type AppConfig struct {
	Version            string `json:"version"`
	MaxImages          int    `json:"max_images"`
	ImageQualityDisplay int   `json:"image_quality_display"`
	ImageQualityPDF     int   `json:"image_quality_pdf"`
}

// Default returns baseline configuration.
func Default() AppConfig {
	return AppConfig{
		Version:             "0.1.0",
		MaxImages:           100,
		ImageQualityDisplay: 80,
		ImageQualityPDF:     85,
	}
}
