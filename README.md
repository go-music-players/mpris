# go-music-players/mpris

Universal MPRIS (Media Player Remote Interfacing Specification) D-Bus implementation for Go music players.

## Overview

This library provides a simple, clean interface for adding MPRIS support to any Go music player application. MPRIS enables desktop integration with panel media controls, keyboard shortcuts, and other system-wide media player features on Linux.

## Features

- ✅ **Simple API** - Implement one interface, get full MPRIS support
- ✅ **Type-safe** - Strong typing for metadata and playback status
- ✅ **Cross-platform build** - Compiles on all platforms (D-Bus only on Linux)
- ✅ **Comprehensive** - Supports all MPRIS 2.2 properties and methods
- ✅ **Well-tested** - Used in production by multiple projects
- ✅ **Zero configuration** - Sensible defaults, customizable when needed

## Installation

```bash
go get github.com/go-music-players/mpris
```

## Quick Start

```go
package main

import (
    "github.com/go-music-players/mpris"
)

// Your music player implementation
type MyPlayer struct {
    // your fields
}

// Implement the mpris.Player interface
func (p *MyPlayer) Play() error { /* ... */ }
func (p *MyPlayer) Pause() error { /* ... */ }
func (p *MyPlayer) Stop() error { /* ... */ }
func (p *MyPlayer) Next() error { /* ... */ }
func (p *MyPlayer) Previous() error { /* ... */ }

func (p *MyPlayer) GetPlaybackStatus() (mpris.PlaybackStatus, error) {
    return mpris.StatusPlaying, nil
}

func (p *MyPlayer) GetMetadata() (*mpris.Metadata, error) {
    return &mpris.Metadata{
        TrackID: "/track/1",
        Title:   "Example Song",
        Artist:  []string{"Example Artist"},
        Album:   "Example Album",
    }, nil
}

func (p *MyPlayer) CanPlay() bool       { return true }
func (p *MyPlayer) CanPause() bool      { return true }
func (p *MyPlayer) CanGoNext() bool     { return true }
func (p *MyPlayer) CanGoPrevious() bool { return false }
func (p *MyPlayer) CanSeek() bool       { return false }
func (p *MyPlayer) CanControl() bool    { return true }

func main() {
    player := &MyPlayer{}

    // Create MPRIS server
    server, err := mpris.NewServer("myplayer", player)
    if err != nil {
        // MPRIS not available (non-Linux or D-Bus issues)
        log.Printf("MPRIS not available: %v", err)
    } else {
        defer server.Close()
        log.Println("MPRIS registered on D-Bus")
    }

    // Your application main loop
    // ...
}
```

## Usage

### Basic Integration

The simplest way to use this library is to implement the `mpris.Player` interface and call `NewServer`:

```go
server, err := mpris.NewServer("myapp", myPlayer)
if err != nil {
    // Handle error (MPRIS not available)
}
defer server.Close()
```

### Updating Status

When your player's state changes, notify the MPRIS server:

```go
// When playback starts
server.UpdateStatus(mpris.StatusPlaying)

// When paused
server.UpdateStatus(mpris.StatusPaused)

// When stopped
server.UpdateStatus(mpris.StatusStopped)
```

### Updating Metadata

When the track changes, update the metadata:

```go
server.UpdateMetadata(&mpris.Metadata{
    TrackID:  "/track/123",
    Title:    "Song Title",
    Artist:   []string{"Artist Name"},
    Album:    "Album Name",
    AlbumArt: "https://example.com/art.jpg",
    Duration: 3 * time.Minute,
})
```

### Automatic Updates

For convenience, you can call `Update()` to fetch both status and metadata from your player:

```go
// Polls player and updates D-Bus
if err := server.Update(); err != nil {
    log.Printf("Failed to update MPRIS: %v", err)
}
```

### Custom Root Properties

You can customize the MPRIS root interface properties:

```go
server, err := mpris.NewServerWithProperties("myapp", myPlayer, mpris.RootProperties{
    CanQuit:             true,  // Application can be quit via MPRIS
    CanRaise:            true,  // Application can be raised (brought to front)
    HasTrackList:        false, // TrackList interface not supported
    Identity:            "My Music Player",
    SupportedUriSchemes: []string{"http", "https", "file"},
    SupportedMimeTypes:  []string{"audio/mpeg", "audio/flac"},
})
```

## API Reference

### Player Interface

Your music player must implement this interface:

```go
type Player interface {
    // Playback control
    Play() error
    Pause() error
    Stop() error
    Next() error
    Previous() error

    // State queries
    GetPlaybackStatus() (PlaybackStatus, error)
    GetMetadata() (*Metadata, error)

    // Capabilities
    CanPlay() bool
    CanPause() bool
    CanGoNext() bool
    CanGoPrevious() bool
    CanSeek() bool
    CanControl() bool
}
```

### PlaybackStatus

```go
const (
    StatusPlaying PlaybackStatus = "Playing"
    StatusPaused  PlaybackStatus = "Paused"
    StatusStopped PlaybackStatus = "Stopped"
)
```

### Metadata

```go
type Metadata struct {
    TrackID  string        // Required: Unique identifier
    Title    string        // Track title
    Artist   []string      // Artist names
    Album    string        // Album name
    AlbumArt string        // Album art URL
    Comment  []string      // Comments (e.g., station name)
    Duration time.Duration // Track length

    // Optional fields
    Genre       []string
    Composer    []string
    Year        int
    TrackNumber int
    DiscNumber  int
    URL         string
}
```

## Examples

### Example: Polling-based Player

```go
func main() {
    player := NewMyPlayer()
    server, _ := mpris.NewServer("myplayer", player)
    defer server.Close()

    // Update MPRIS every 5 seconds
    ticker := time.NewTicker(5 * time.Second)
    for range ticker.C {
        server.Update()
    }
}
```

### Example: Event-based Player

```go
func main() {
    player := NewMyPlayer()
    server, _ := mpris.NewServer("myplayer", player)
    defer server.Close()

    // Update MPRIS when player state changes
    player.OnStateChange(func(status mpris.PlaybackStatus) {
        server.UpdateStatus(status)
    })

    player.OnTrackChange(func(metadata *mpris.Metadata) {
        server.UpdateMetadata(metadata)
    })

    // Run player
    player.Run()
}
```

## Testing

Test your MPRIS integration with D-Bus commands:

```bash
# Check if registered
dbus-send --session --print-reply --dest=org.freedesktop.DBus \
  /org/freedesktop/DBus org.freedesktop.DBus.ListNames | grep myplayer

# Get playback status
dbus-send --session --print-reply \
  --dest=org.mpris.MediaPlayer2.myplayer \
  /org/mpris/MediaPlayer2 \
  org.freedesktop.DBus.Properties.Get \
  string:org.mpris.MediaPlayer2.Player string:PlaybackStatus

# Get metadata
dbus-send --session --print-reply \
  --dest=org.mpris.MediaPlayer2.myplayer \
  /org/mpris/MediaPlayer2 \
  org.freedesktop.DBus.Properties.Get \
  string:org.mpris.MediaPlayer2.Player string:Metadata

# Control playback
dbus-send --session \
  --dest=org.mpris.MediaPlayer2.myplayer \
  /org/mpris/MediaPlayer2 \
  org.mpris.MediaPlayer2.Player.PlayPause

dbus-send --session \
  --dest=org.mpris.MediaPlayer2.myplayer \
  /org/mpris/MediaPlayer2 \
  org.mpris.MediaPlayer2.Player.Next
```

## Projects Using This Library

- **[HeosTUI](https://github.com/stashluk/heostui)** - Terminal UI for HEOS-enabled devices
- **[stmp](https://github.com/wildeyedskies/stmp)** - Subsonic terminal music player (pending)
- **Your project here!** - Open a PR to add your project

## Platform Support

| Platform | Support | Notes |
|----------|---------|-------|
| Linux | ✅ Full | Requires D-Bus session bus |
| macOS | ⚠️ Compiles | MPRIS not functional (no D-Bus) |
| Windows | ⚠️ Compiles | MPRIS not functional (no D-Bus) |

The library compiles on all platforms but MPRIS functionality is Linux-only (D-Bus requirement).

## Comparison with Other Libraries

### Why not use godbus directly?

godbus is excellent but low-level. This library provides:
- Higher-level abstraction (implement one interface vs managing D-Bus details)
- Type-safe metadata handling
- Automatic property management
- Introspection setup
- Tested against multiple desktop environments

### Why not use other MPRIS libraries?

Most existing Go MPRIS libraries are:
- Abandoned or unmaintained
- Tightly coupled to specific applications
- Missing modern features
- Not well-documented

This library is actively maintained by the go-music community.

## Contributing

Contributions are welcome! Areas of interest:

- **Additional platforms** - Investigate alternatives for macOS/Windows
- **Testing** - More comprehensive test coverage
- **Documentation** - More examples and use cases
- **Features** - TrackList interface, playlists, ratings

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

MIT License - See [LICENSE](LICENSE) for details.

## Related Projects

- **[go-music-players/backend](https://github.com/go-music-players/backend)** - Universal backend interface
- **[go-music-players/notifications](https://github.com/go-music-players/notifications)** - Desktop notifications

## Specifications

This library implements:
- [MPRIS D-Bus Interface Specification v2.2](https://specifications.freedesktop.org/mpris-spec/2.2/)
- [D-Bus Specification](https://dbus.freedesktop.org/doc/dbus-specification.html)

## Support

- **Issues**: https://github.com/go-music-players/mpris/issues
- **Discussions**: https://github.com/go-music-players/mpris/discussions
- **Matrix**: #go-music-players:matrix.org

## Acknowledgments

- Extracted from [HeosTUI](https://github.com/stashluk/heostui)
- Based on MPRIS implementations from stmp and other projects
- Built on [godbus](https://github.com/godbus/dbus)
