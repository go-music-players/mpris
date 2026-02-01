//go:build linux

package mpris

import (
	"fmt"
	"sync"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	mprisInterface       = "org.mpris.MediaPlayer2"
	mprisPlayerInterface = "org.mpris.MediaPlayer2.Player"
	mprisObjectPath      = "/org/mpris/MediaPlayer2"
)

// Server implements the MPRIS D-Bus interface for a media player
type Server struct {
	player   Player
	conn     *dbus.Conn
	props    *prop.Properties
	busName  string
	rootProps RootProperties

	mu           sync.RWMutex
	metadata     map[string]dbus.Variant
	playState    PlaybackStatus
	lastMetadata *Metadata
}

// NewServer creates a new MPRIS D-Bus server for the given player
func NewServer(appName string, player Player) (*Server, error) {
	return NewServerWithProperties(appName, player, RootProperties{
		CanQuit:             true,
		CanRaise:            false,
		HasTrackList:        false,
		Identity:            appName,
		SupportedUriSchemes: []string{},
		SupportedMimeTypes:  []string{},
	})
}

// NewServerWithProperties creates a new MPRIS server with custom root properties
func NewServerWithProperties(appName string, player Player, rootProps RootProperties) (*Server, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to session bus: %w", err)
	}

	busName := fmt.Sprintf("org.mpris.MediaPlayer2.%s", appName)

	s := &Server{
		player:    player,
		conn:      conn,
		busName:   busName,
		rootProps: rootProps,
		metadata:  make(map[string]dbus.Variant),
		playState: StatusStopped,
	}

	// Request bus name
	reply, err := conn.RequestName(busName, dbus.NameFlagReplaceExisting)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to request bus name: %w", err)
	}

	if reply != dbus.RequestNameReplyPrimaryOwner {
		conn.Close()
		return nil, fmt.Errorf("bus name already taken")
	}

	// Export root interface
	if err := conn.Export(s, mprisObjectPath, mprisInterface); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to export root interface: %w", err)
	}

	// Export player interface
	if err := conn.Export(s, mprisObjectPath, mprisPlayerInterface); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to export player interface: %w", err)
	}

	// Set up properties
	s.props, err = prop.Export(conn, mprisObjectPath, s.createPropSpec())
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to export properties: %w", err)
	}

	// Export introspection
	if err := s.exportIntrospection(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to export introspection: %w", err)
	}

	return s, nil
}

// Close closes the MPRIS server and releases the D-Bus connection
func (s *Server) Close() error {
	if s.conn != nil {
		s.conn.Close()
	}
	return nil
}

// UpdateStatus updates the playback status on D-Bus
func (s *Server) UpdateStatus(status PlaybackStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.playState = status
	s.props.SetMust(mprisPlayerInterface, "PlaybackStatus", string(status))
	return nil
}

// UpdateMetadata updates the track metadata on D-Bus
func (s *Server) UpdateMetadata(metadata *Metadata) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if metadata == nil {
		s.metadata = make(map[string]dbus.Variant)
		s.props.SetMust(mprisPlayerInterface, "Metadata", s.metadata)
		s.lastMetadata = nil
		return nil
	}

	s.lastMetadata = metadata

	// Build MPRIS metadata dictionary
	s.metadata = make(map[string]dbus.Variant)

	// Required: Track ID
	trackID := metadata.TrackID
	if trackID == "" {
		trackID = "/org/mpris/MediaPlayer2/track/0"
	}
	s.metadata["mpris:trackid"] = dbus.MakeVariant(dbus.ObjectPath(trackID))

	// Common fields
	if metadata.Title != "" {
		s.metadata["xesam:title"] = dbus.MakeVariant(metadata.Title)
	}
	if len(metadata.Artist) > 0 {
		s.metadata["xesam:artist"] = dbus.MakeVariant(metadata.Artist)
	}
	if metadata.Album != "" {
		s.metadata["xesam:album"] = dbus.MakeVariant(metadata.Album)
	}
	if metadata.AlbumArt != "" {
		s.metadata["mpris:artUrl"] = dbus.MakeVariant(metadata.AlbumArt)
	}
	if len(metadata.Comment) > 0 {
		s.metadata["xesam:comment"] = dbus.MakeVariant(metadata.Comment)
	}

	// Duration (in microseconds)
	if metadata.Duration > 0 {
		s.metadata["mpris:length"] = dbus.MakeVariant(int64(metadata.Duration.Microseconds()))
	}

	// Optional fields
	if len(metadata.Genre) > 0 {
		s.metadata["xesam:genre"] = dbus.MakeVariant(metadata.Genre)
	}
	if len(metadata.Composer) > 0 {
		s.metadata["xesam:composer"] = dbus.MakeVariant(metadata.Composer)
	}
	if metadata.Year > 0 {
		s.metadata["xesam:contentCreated"] = dbus.MakeVariant(fmt.Sprintf("%d", metadata.Year))
	}
	if metadata.TrackNumber > 0 {
		s.metadata["xesam:trackNumber"] = dbus.MakeVariant(int32(metadata.TrackNumber))
	}
	if metadata.DiscNumber > 0 {
		s.metadata["xesam:discNumber"] = dbus.MakeVariant(int32(metadata.DiscNumber))
	}
	if metadata.URL != "" {
		s.metadata["xesam:url"] = dbus.MakeVariant(metadata.URL)
	}

	s.props.SetMust(mprisPlayerInterface, "Metadata", s.metadata)
	return nil
}

// Update refreshes both status and metadata from the player
func (s *Server) Update() error {
	status, err := s.player.GetPlaybackStatus()
	if err != nil {
		return fmt.Errorf("failed to get playback status: %w", err)
	}

	metadata, err := s.player.GetMetadata()
	if err != nil {
		return fmt.Errorf("failed to get metadata: %w", err)
	}

	if err := s.UpdateStatus(status); err != nil {
		return err
	}

	return s.UpdateMetadata(metadata)
}

// MPRIS Root Interface Methods

// Raise brings the player to the front (optional, can be no-op)
func (s *Server) Raise() *dbus.Error {
	return nil
}

// Quit quits the player (optional, can be no-op)
func (s *Server) Quit() *dbus.Error {
	return nil
}

// MPRIS Player Interface Methods

// Next skips to the next track
func (s *Server) Next() *dbus.Error {
	if err := s.player.Next(); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// Previous goes to the previous track
func (s *Server) Previous() *dbus.Error {
	if err := s.player.Previous(); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// Pause pauses playback
func (s *Server) Pause() *dbus.Error {
	if err := s.player.Pause(); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// PlayPause toggles play/pause
func (s *Server) PlayPause() *dbus.Error {
	s.mu.RLock()
	state := s.playState
	s.mu.RUnlock()

	var err error
	if state == StatusPlaying {
		err = s.player.Pause()
	} else {
		err = s.player.Play()
	}

	if err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// Stop stops playback
func (s *Server) Stop() *dbus.Error {
	if err := s.player.Stop(); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// Play starts playback
func (s *Server) Play() *dbus.Error {
	if err := s.player.Play(); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

// Seek is not supported by most players
func (s *Server) Seek(offset int64) *dbus.Error {
	return dbus.MakeFailedError(fmt.Errorf("seek not supported"))
}

// SetPosition is not supported by most players
func (s *Server) SetPosition(trackID dbus.ObjectPath, position int64) *dbus.Error {
	return dbus.MakeFailedError(fmt.Errorf("set position not supported"))
}

// OpenUri is not supported by most players
func (s *Server) OpenUri(uri string) *dbus.Error {
	return dbus.MakeFailedError(fmt.Errorf("open uri not supported"))
}

// createPropSpec creates the property specification for MPRIS
func (s *Server) createPropSpec() map[string]map[string]*prop.Prop {
	return map[string]map[string]*prop.Prop{
		mprisInterface: {
			"CanQuit": {
				Value:    s.rootProps.CanQuit,
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"CanRaise": {
				Value:    s.rootProps.CanRaise,
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"HasTrackList": {
				Value:    s.rootProps.HasTrackList,
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"Identity": {
				Value:    s.rootProps.Identity,
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"SupportedUriSchemes": {
				Value:    s.rootProps.SupportedUriSchemes,
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"SupportedMimeTypes": {
				Value:    s.rootProps.SupportedMimeTypes,
				Writable: false,
				Emit:     prop.EmitTrue,
			},
		},
		mprisPlayerInterface: {
			"PlaybackStatus": {
				Value:    string(StatusStopped),
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"Metadata": {
				Value:    s.metadata,
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"CanGoNext": {
				Value:    s.player.CanGoNext(),
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"CanGoPrevious": {
				Value:    s.player.CanGoPrevious(),
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"CanPlay": {
				Value:    s.player.CanPlay(),
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"CanPause": {
				Value:    s.player.CanPause(),
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"CanSeek": {
				Value:    s.player.CanSeek(),
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"CanControl": {
				Value:    s.player.CanControl(),
				Writable: false,
				Emit:     prop.EmitTrue,
			},
		},
	}
}

// exportIntrospection exports introspection data
func (s *Server) exportIntrospection() error {
	node := &introspect.Node{
		Name: mprisObjectPath,
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			prop.IntrospectData,
			{
				Name:    mprisInterface,
				Methods: introspect.Methods(s),
				Properties: []introspect.Property{
					{Name: "CanQuit", Type: "b", Access: "read"},
					{Name: "CanRaise", Type: "b", Access: "read"},
					{Name: "HasTrackList", Type: "b", Access: "read"},
					{Name: "Identity", Type: "s", Access: "read"},
					{Name: "SupportedUriSchemes", Type: "as", Access: "read"},
					{Name: "SupportedMimeTypes", Type: "as", Access: "read"},
				},
			},
			{
				Name:    mprisPlayerInterface,
				Methods: introspect.Methods(s),
				Properties: []introspect.Property{
					{Name: "PlaybackStatus", Type: "s", Access: "read"},
					{Name: "Metadata", Type: "a{sv}", Access: "read"},
					{Name: "CanGoNext", Type: "b", Access: "read"},
					{Name: "CanGoPrevious", Type: "b", Access: "read"},
					{Name: "CanPlay", Type: "b", Access: "read"},
					{Name: "CanPause", Type: "b", Access: "read"},
					{Name: "CanSeek", Type: "b", Access: "read"},
					{Name: "CanControl", Type: "b", Access: "read"},
				},
			},
		},
	}

	return s.conn.Export(
		introspect.NewIntrospectable(node),
		mprisObjectPath,
		"org.freedesktop.DBus.Introspectable",
	)
}
