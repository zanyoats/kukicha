package command

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
)

var ErrInvalidScrobble = errors.New("invalid scrobble")
var ErrScrobbleTrackNotFound = errors.New("scrobble track not found")

//go:embed sql/record_scrobble.sql
var recordScrobbleSQL string

//go:embed sql/record_album_played_at.sql
var recordAlbumPlayedAtSQL string

//go:embed sql/record_now_playing.sql
var recordNowPlayingSQL string

//go:embed sql/scrobble_track_exists.sql
var scrobbleTrackExistsSQL string

// ScrobbleRequest uses a decimal string ID and a Unix millisecond start time.
// Submission is a pointer to distinguish false from an omitted field.
type ScrobbleRequest struct {
	ID         int64 `json:"id,string"`
	Time       int64 `json:"time"`
	Submission *bool `json:"submission"`
}

type scrobble struct {
	trackID   int64
	playedAt  int64
	completed bool
	verified  bool
}

func (s *scrobble) record(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var exists bool
	// Read first on every attempt. In WAL mode a competing writer can then
	// fail the write upgrade promptly, freeing the connection for readers.
	err = tx.QueryRowContext(ctx, scrobbleTrackExistsSQL,
		s.trackID, s.trackID, s.playedAt, s.trackID, s.playedAt).Scan(&exists)
	if err != nil {
		return err
	}
	// A rebuild can remove a verified track while its play is queued.
	// The stable library_track_ids row still backs the playback history.
	if !exists && !s.verified {
		return ErrScrobbleTrackNotFound
	}
	s.verified = true
	if s.completed {
		if _, err = tx.ExecContext(ctx, recordScrobbleSQL, s.trackID, s.playedAt); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, recordAlbumPlayedAtSQL,
			sql.Named("track_id", s.trackID), sql.Named("played_at", s.playedAt)); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, recordNowPlayingSQL, s.trackID, s.playedAt, s.completed); err != nil {
		return err
	}
	return tx.Commit()
}
