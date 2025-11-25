# AI Coding Agent Instructions for `holiday-bingo`

Concise, project-specific guidance to be immediately productive. Focus on actual patterns present in the repo (Go + Fyne UI + PDF + Unsplash).

## Big Picture Architecture
- Three primary runnable entrypoints under `cmd/`:
  - `cmd/main.go`: Desktop game UI (Fyne). Loads images from `img/`, shuffles, shows current + history.
  - `cmd/fetchimages/main.go`: Batch image importer from Unsplash API (requires `UNSPLASH_API_KEY` in `.env`). Enforces simple in-process rate limiting (maxRequests = 10) and waits an hour if exceeded.
  - `cmd/cardtest/main.go`: Generates sample bingo cards as PDFs via `pkg/cardgen` (note: template path currently uses `card_template.html.html` which does not exist; likely intended `card_template.html`).
- Core domain packages under `pkg/`:
  - `cardgen`: Constructs bingo card model (`Card` with 25 slots, center forced to `FREE`) and renders PDFs using `gofpdf`; does not currently parse the HTML templates (templates appear aspirational / future integration).
  - `unsplash`: Handles external API calls, JSON parsing, image persistence to sequential filenames (`img/imgN.jpg`). Simple global request counter for throttling.
  - `icons`: Convenience access to Fyne theme icons (currently unused in main UI).
  - `secrets`: Thin wrapper for loading `.env` via `godotenv` (duplicated manual loads in entrypoints).
- UI templates (`pkg/cardgen/templates/*.html`) and `ui/index.html` are not wired to runtime code; PDF generation is direct via GoFPDF.

## Data & File Conventions
- Images stored in `img/` directory; filenames auto-assigned `img/img<number>.jpg` by `unsplash.SavePhoto`.
- Card generation requires minimum 24 images (center becomes `FREE`). Shuffling uses per-card `rand.Seed(time.Now().UnixNano())` (non-deterministic, potential repeat seeds when generating multiple cards rapidly).
- Card IDs follow pattern `XX123` (two uppercase letters + three digits). Not persisted beyond PDF output.
- PDFs saved to `cards/` with naming `HolidayBingo_<CardID>.pdf`.

## Environment & Secrets
- `.env` must define `UNSPLASH_API_KEY` for fetch operations and test fetch script.
- All executables call `godotenv.Load()` directly; adding new commands should follow same pattern or centralize through `pkg/secrets.LoadEnv()`.

## Build & Run Workflows (Windows PowerShell examples)
```pwsh
# Run main game (requires populated img/)
go run ./cmd/main.go

# Fetch up to 24 (looped) images (will sleep when hitting limit)
go run ./cmd/fetchimages/main.go

# Generate 3 test cards (ensure >=24 images in img/)
go run ./cmd/cardtest/main.go

# Single test image fetch (alternate script)
go run ./test_fetch_image.go
```

## External Dependencies & Integration Points
- Fyne (GUI): Uses global state vars in `cmd/main.go`; updates UI by mutating containers and calling `.Refresh()`. Images wrapped as `fyne.Resource` via `fyne.NewStaticResource` after in-memory resize (`nfnt/resize`).
- Unsplash API: `GetPhoto()` builds a multi-keyword query; logs headers + raw JSON body for debugging (high verbosity). Errors if `UNSPLASH_API_KEY` missing. Orientation forced `squarish`.
- PDF (`github.com/jung-kurt/gofpdf`): Layout constants inside `SaveToPDF`; each non-center cell draws an image scaled to fit + a ZapfDingbats checkbox symbol (currently static, not interactive beyond rendering).

## Patterns & Conventions to Follow
- Image optimization before display: Resize to max 800px in largest dimension using `resize.Lanczos3` (`optimizeImage` in `cmd/main.go`). Mirror logic if introducing new image ingestion paths.
- Shuffling pattern: Fisher-Yates for the global game image list (`startNewGame`) and `rand.Shuffle` for per-card image allocation in `cardgen.GenerateCards`.
- Logging strategy: `log.Printf` / `log.Println` scattered; no structured logging. Maintain consistency (avoid mixing other logging frameworks unless refactoring globally).
- Rate limiting: Global `requestCount` + `maxRequests`; if extending, preserve `unsplash.CanMakeRequest()` gate or replace with more robust token bucket without breaking existing calls.

## Notable Gaps / Potential Cleanup (Do not assume already implemented)
- HTML templates not parsed by `cardgen`; adding template support would require reading file, substituting placeholders, or removing unused template assets.
- Incorrect template path in `cmd/cardtest/main.go` (`card_template.html.html`). Fix before relying on template path.
- No persistence of game state, scores, or bingo validation logic (buttons marked TODO). Add new features under `pkg/` with clear, single-responsibility packages.
- No tests presently (despite indirect dependency on `testify`); `test_fetch_image.go` is a utility script, not a `_test.go` file.

## Safe Extension Guidelines
- For new commands: place in `cmd/<name>/main.go`, call `secrets.LoadEnv()` early if API access required.
- For new PDF features: extend `cardgen.SaveToPDF` or add helper preserving sizing constants and centering math.
- For additional APIs: emulate `unsplash` structure (separate package, minimal global state, explicit save function).
- For UI changes: prefer constructing new `container.New*` composites; avoid mutating unrelated global variables—introduce a struct to encapsulate state if refactoring.

## Quick Reference to Key Files
- Game UI: `cmd/main.go`
- Image fetcher: `cmd/fetchimages/main.go`
- Card generator CLI: `cmd/cardtest/main.go`
- Card logic/PDF: `pkg/cardgen/cardgen.go`
- Unsplash integration: `pkg/unsplash/unsplash.go`
- Env loader: `pkg/secrets/secrets.go`

## Common Pitfalls
- Insufficient images (<24) => card generation fails early.
- Missing `.env` or API key => fatal error on fetch scripts.
- Large image dimensions without optimization risk memory usage; reuse `optimizeImage`.
- Repeated seeding with `time.Now().UnixNano()` inside loops may reduce randomness; consider single seed if deterministic tests needed.

## Examples
- Add a new 10-card PDF batch:
```go
generator := cardgen.NewGenerator("pkg/cardgen/templates/card_template.html")
generator.SetImages(images) // ensure >=24
cards, _ := generator.GenerateCards(10)
_ = generator.SaveToPDF(cards, "cards")
```
- Fetch until directory has 50 images (loop calling `unsplash.GetPhoto()` + `SavePhoto()` respecting `CanMakeRequest()`).

---
Provide feedback on unclear sections (e.g., template intent, planned bingo verification) and request additions; this file documents only current, observable state.
