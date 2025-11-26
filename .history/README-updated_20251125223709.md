## Native Desktop Application

In addition to the web version, Holiday Bingo includes a native desktop GUI built with [Fyne](https://fyne.io/).

### Building the Native App

```bash
# Install Fyne dependencies (one-time setup)
go get fyne.io/fyne/v2

# Build for your current platform
go build -o bin/holiday-bingo-native ./cmd/native/

# Or use the build script for cross-platform builds
chmod +x build-native.sh
./build-native.sh
```

### Running the Native App

```bash
# Run the native application
./bin/holiday-bingo-native
```

The native app provides the same functionality as the web version but runs as a standalone desktop application without requiring a web browser.

### Native App Features

- **Native GUI**: True desktop application with native window controls
- **Cross-platform**: Builds for Windows, macOS, and Linux
- **Self-contained**: No external dependencies or web server required
- **Same game logic**: Uses identical game and asset management packages
- **Thread-safe**: Proper synchronization for UI updates

### Distribution

Built binaries are available in the `bin/` directory:
- `holiday-bingo-windows.exe` - Windows executable
- `holiday-bingo-macos` - macOS (Intel) executable
- `holiday-bingo-macos-arm64` - macOS (Apple Silicon) executable
- `holiday-bingo-linux` - Linux executable

## API Reference

### Application Endpoints

The Holiday Bingo application provides the following REST API endpoints:

- `GET /` - Web UI (serves the main game interface)
- `GET /health` - Health check endpoint (returns `{"status": "ok"}`)
- `GET /config` - Application configuration (returns app settings as JSON)
- `POST /game/start` - Start new game (initializes shuffled image sequence)
- `GET /game/next` - Get next image (returns image metadata for bingo game)
- `GET /img/{filename}` - Serve game images (static file serving)

### Response Formats

All API responses are JSON. See code comments in `cmd/server/main.go` for detailed schemas.

### External APIs

The application optionally integrates with:
- **Unsplash API**: For fetching holiday-themed images when `UNSPLASH_API_KEY` is configured
- **MCP (Model Context Protocol)**: Development-only tools for enhanced AI assistance
