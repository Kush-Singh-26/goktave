package engine

import (
	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

// CreatePlaylist creates a new empty playlist with the given name.
func (e *DefaultEngine) CreatePlaylist(name string) error {
	return e.db.CreatePlaylist(name)
}

// DeletePlaylist removes the playlist with the given name.
func (e *DefaultEngine) DeletePlaylist(name string) error {
	return e.db.DeletePlaylist(name)
}

// GetPlaylists returns all playlists stored in the database.
func (e *DefaultEngine) GetPlaylists() ([]db.Playlist, error) {
	return e.db.GetPlaylists()
}

// AddTrackToPlaylist adds a track to the named playlist if not already present.
func (e *DefaultEngine) AddTrackToPlaylist(playlistName string, videoID string) error {
	return e.db.AddTrackToPlaylist(playlistName, videoID)
}

// RemoveTrackFromPlaylist removes a track from the named playlist.
func (e *DefaultEngine) RemoveTrackFromPlaylist(playlistName string, videoID string) error {
	return e.db.RemoveTrackFromPlaylist(playlistName, videoID)
}

// GetPlaylistTracks returns all tracks in the named playlist.
func (e *DefaultEngine) GetPlaylistTracks(name string) ([]provider.Track, error) {
	return e.db.GetPlaylistTracks(name)
}

// PlayPlaylist clears the queue and starts playing the named playlist.
func (e *DefaultEngine) PlayPlaylist(name string) error {
	tracks, err := e.db.GetPlaylistTracks(name)
	if err != nil {
		return err
	}
	return e.PlayTracks(tracks)
}

// PlayTracks clears the queue and starts playing the given list of tracks.
func (e *DefaultEngine) PlayTracks(tracks []provider.Track) error {
	if len(tracks) == 0 {
		return nil
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	e.queue = make([]provider.Track, len(tracks)-1)
	copy(e.queue, tracks[1:])
	e.saveQueue()
	return e.playLockedAfterEnd(tracks[0], true, db.PlaybackEndManualSkip)
}
