# AI Coding Agent Instructions for `holiday-bingo`

Concise, project-specific guidance for fully agentic development. Focus on actual patterns present in the repo (Go + Fyne UI + PDF + Unsplash) and required multi-agent workflow (Planner, Implementer, Reviewer, Orchestrator, Performance Auditor). These instructions supersede generic defaults.

## Agentic Workflow (MANDATORY)
Always execute work through explicit phases:
1. Planner Agent: Decompose request into concrete, minimal, ordered TODO items using the todo list tool. No coding before list exists.
2. Context Auditor: Read only necessary files; avoid speculative edits. Confirm assumptions against codebase.
3. Implementer: Apply smallest focused patches (`apply_patch`). Never bundle unrelated changes. Maintain existing style.
4. Reviewer Agent: After each patch, re-read changed file region; verify formatting, compile/lint expectations; queue follow-up TODO if fix needed.
5. Orchestrator: Update TODO statuses one at a time—set next item to `in-progress`, mark completed immediately when done.
6. Performance Auditor: For any new loop, concurrency, or IO path, note complexity & potential bottlenecks; if > O(n^2) or blocking IO inside high-frequency path, add optimization TODO.
7. Logging Steward: Ensure new executable code emits structured JSON logs (level, timestamp RFC3339, component, event, meta). Use centralized logger (to be scaffolded in `pkg/logging`).

Rules:
- NEVER skip planner or reviewer phases.
- EVERY user feature request must map to ≥1 TODO item.
- ONE in-progress TODO at any time.
- Patches must show only necessary context (avoid wide refactors).
- If ambiguity exists, add a "clarify" TODO instead of guessing.
- Prefer introducing new packages under `pkg/` with single responsibility.
- Use dependency-free standard lib where possible; avoid commercial libs.

## Multi-Agent Prompts (Internal)
- Planner Prompt: "List smallest verifiable steps to satisfy request—no code." 
- Reviewer Prompt: "Check correctness, style, side effects, logging coverage, and performance red flags." 
- Performance Prompt: "Assess complexity & memory footprint of new additions—suggest optimization if needed." 

## Structured Logging Standard
Log lines must be JSON: `{"ts":"<RFC3339>","level":"info|error|debug","component":"<pkg/subsystem>","event":"<noun-verb>","meta":{...}}`.
Never log sensitive secrets or full image binary blobs. Summarize image actions with dimensions + filename only.

## Future Packages (Scaffolding Targets)
- `pkg/logging`: Central JSON logger + helpers (`Info`, `Error`, `With`).
- `pkg/id`: Non-ambiguous 5-char uppercase ID generator (exclude I,L,O,0,1).
- `pkg/game`: Encapsulate state (images, history, current index, pause flags).
- `pkg/assets`: Image manifest, optimization tiers, cap management.
- `pkg/verify`: Bingo pattern verification.
- `pkg/score`: Player, team, scoreboard aggregation.
- `pkg/server`: HTTP/WS endpoints (start game, next image, pause bingo, verify card, status).

## Code Change Principles
1. Minimal Surface: Touch only required files per task.
2. Explicit State: Replace current globals gradually with structs (introduce adapter layer, do not break existing UI until migrated).
3. Deterministic IDs: All new card IDs from `pkg/id`.
4. Image Handling: One optimization pass; reuse cached resized forms.
5. Concurrency: Use buffered channels + contexts; avoid unbounded goroutines.
6. Errors: Return wrapped `fmt.Errorf("component: context: %w", err)`; log once at boundary.
7. Testing: For each new package add at least one unit test (future—currently absent; create TODOs for tests where missing).

## Validation Checklist (Pre-Completion)
- TODO status updated.
- Patch compiles (if build system present).
- Logging added for new flows.
- No magic constants leaked—centralize if reused ≥2 times.
- Performance notes added if complexity not O(n) or includes disk/network inside UI critical path.

## Escalation / Clarification
If user request conflicts with existing architecture, add `architecture-clarify` TODO and pause implementation until clarified.
If external dependency blocked (corporate environment), provide offline fallback strategy.

---
Original repository summary retained below for domain specifics.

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
