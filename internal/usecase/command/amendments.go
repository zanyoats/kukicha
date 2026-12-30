package command

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/zanyoats/kukicha/internal/app"
)

var (
	ErrAmendmentTitle  = errors.New("Enter a single-line title or leave the field empty to use the original.")
	ErrAmendmentNumber = errors.New("Track and disc numbers must be positive integers.")
	ErrAmendmentTracks = errors.New("The track list does not match this album. Reopen the editor and try again.")
)

type TrackAmendment struct {
	ID          int64  `json:"track_id"`
	Title       string `json:"title"`
	TrackNumber *int   `json:"track_number"`
	DiscNumber  *int   `json:"disc_number"`
}

func validAmendmentTitle(title string) bool {
	return title != app.UnknownItem && !strings.ContainsAny(title, "\r\n\x00")
}

// SaveAmendments replaces the album title and all visible track amendments
// together. Empty fields inherit the saved tags on the next build.
func SaveAmendments(ctx context.Context, db *sql.DB, albumID int64, title string, tracks []TrackAmendment) error {
	title = strings.TrimSpace(title)
	if !validAmendmentTitle(title) {
		return ErrAmendmentTitle
	}
	edits := make(map[int64]TrackAmendment, len(tracks))
	for _, t := range tracks {
		if _, duplicate := edits[t.ID]; duplicate || t.ID <= 0 {
			return ErrAmendmentTracks
		}
		t.Title = strings.TrimSpace(t.Title)
		if !validAmendmentTitle(t.Title) {
			return ErrAmendmentTitle
		}
		if (t.TrackNumber != nil && *t.TrackNumber <= 0) || (t.DiscNumber != nil && *t.DiscNumber <= 0) {
			return ErrAmendmentNumber
		}
		edits[t.ID] = t
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Take the SQLite write lock before checking membership. This deletion
	// rolls back if a build or storage change has made the editor stale.
	if _, err := tx.ExecContext(ctx, `DELETE FROM track_amendments WHERE track_id IN
        (SELECT id FROM available_library_tracks WHERE album_id = ?)`, albumID); err != nil {
		return err
	}
	var key string
	if err := tx.QueryRowContext(ctx, `SELECT i.album_key FROM available_library_albums a
        JOIN library_album_ids i ON i.id = a.id WHERE a.id = ?`, albumID).Scan(&key); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, "SELECT id FROM available_library_tracks WHERE album_id = ?", albumID)
	if err != nil {
		return err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		if _, ok := edits[id]; !ok {
			return ErrAmendmentTracks
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if count != len(edits) {
		return ErrAmendmentTracks
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM album_amendments WHERE album_key = ?", key); err != nil {
		return err
	}
	if title != "" {
		if _, err := tx.ExecContext(ctx, "INSERT INTO album_amendments (album_key, title) VALUES (?, ?)", key, title); err != nil {
			return err
		}
	}
	for _, t := range edits {
		if t.Title == "" && t.TrackNumber == nil && t.DiscNumber == nil {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO track_amendments (track_id, title, track_number, disc_number)
            VALUES (?, NULLIF(?, ''), ?, ?)`, t.ID, t.Title, t.TrackNumber, t.DiscNumber); err != nil {
			return err
		}
	}
	return tx.Commit()
}
