//go:build !linux

package mpris

import "fmt"

// Server stub for non-Linux platforms
type Server struct{}

// NewServer returns an error on non-Linux platforms
func NewServer(appName string, player Player) (*Server, error) {
	return nil, fmt.Errorf("MPRIS is only available on Linux (requires D-Bus)")
}

// NewServerWithProperties returns an error on non-Linux platforms
func NewServerWithProperties(appName string, player Player, rootProps RootProperties) (*Server, error) {
	return nil, fmt.Errorf("MPRIS is only available on Linux (requires D-Bus)")
}

// Close is a no-op on non-Linux platforms
func (s *Server) Close() error {
	return nil
}

// UpdateStatus is a no-op on non-Linux platforms
func (s *Server) UpdateStatus(status PlaybackStatus) error {
	return nil
}

// UpdateMetadata is a no-op on non-Linux platforms
func (s *Server) UpdateMetadata(metadata *Metadata) error {
	return nil
}

// Update is a no-op on non-Linux platforms
func (s *Server) Update() error {
	return nil
}
