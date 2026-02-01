package mpris

import "time"

// Player represents a media player that can be controlled via MPRIS
type Player interface {
	// Playback control methods
	Play() error
	Pause() error
	Stop() error
	Next() error
	Previous() error

	// State query methods
	GetPlaybackStatus() (PlaybackStatus, error)
	GetMetadata() (*Metadata, error)

	// Capability methods
	CanPlay() bool
	CanPause() bool
	CanGoNext() bool
	CanGoPrevious() bool
	CanSeek() bool
	CanControl() bool
}

// PlaybackStatus represents the current playback state
type PlaybackStatus string

const (
	StatusPlaying PlaybackStatus = "Playing"
	StatusPaused  PlaybackStatus = "Paused"
	StatusStopped PlaybackStatus = "Stopped"
)

// Metadata represents track metadata exposed via MPRIS
type Metadata struct {
	// Required fields
	TrackID string // Unique track identifier

	// Common fields
	Title    string   // Track title (xesam:title)
	Artist   []string // Artist names (xesam:artist)
	Album    string   // Album name (xesam:album)
	AlbumArt string   // Album art URL (mpris:artUrl)

	// Optional fields
	Comment  []string      // Comments (xesam:comment)
	Duration time.Duration // Track length (mpris:length in microseconds)
	Position time.Duration // Current position (not in metadata, but useful)

	// Additional xesam fields (optional)
	Genre        []string // Music genre
	Composer     []string // Composer names
	Year         int      // Release year
	TrackNumber  int      // Track number in album
	DiscNumber   int      // Disc number in set
	URL          string   // Track URL
	ContentRating string  // Content rating
}

// RootProperties represents MPRIS root interface properties
type RootProperties struct {
	CanQuit            bool
	CanRaise           bool
	HasTrackList       bool
	Identity           string   // Application name
	SupportedUriSchemes []string // Supported URI schemes
	SupportedMimeTypes  []string // Supported MIME types
}
