package query

import (
	"context"
	"database/sql"
	_ "embed"
)

//go:embed sql/amended_albums.sql
var amendedAlbumsSQL string

//go:embed sql/album_amendments.sql
var albumAmendmentsSQL string

type AmendedAlbum struct {
	ID                        int64
	Artist, Title, SavedTitle string
}

func AmendedAlbums(ctx context.Context, db *sql.DB) ([]AmendedAlbum, error) {
	rows, err := db.QueryContext(ctx, amendedAlbumsSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var albums []AmendedAlbum
	for rows.Next() {
		var a AmendedAlbum
		if err := rows.Scan(&a.ID, &a.Artist, &a.Title, &a.SavedTitle); err != nil {
			return nil, err
		}
		albums = append(albums, a)
	}
	return albums, rows.Err()
}

type AlbumAmendments struct {
	ID                           int64
	Artist, OriginalTitle, Title string
	Tracks                       []AmendmentTrack
}

type AmendmentTrack struct {
	ID                                      int64
	Filename, OriginalTitle, Title          string
	OriginalTrackNumber, OriginalDiscNumber *int
	TrackNumber, DiscNumber                 *int
}

func LoadAlbumAmendments(ctx context.Context, db *sql.DB, id int64) (AlbumAmendments, error) {
	a := AlbumAmendments{ID: id}
	rows, err := db.QueryContext(ctx, albumAmendmentsSQL, id)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	for rows.Next() {
		var t AmendmentTrack
		if err := rows.Scan(&a.Artist, &a.OriginalTitle, &a.Title, &t.ID, &t.Filename,
			&t.OriginalTitle, &t.OriginalTrackNumber, &t.OriginalDiscNumber,
			&t.Title, &t.TrackNumber, &t.DiscNumber); err != nil {
			return a, err
		}
		a.Tracks = append(a.Tracks, t)
	}
	if err := rows.Err(); err != nil {
		return a, err
	}
	if len(a.Tracks) == 0 {
		return a, sql.ErrNoRows
	}
	return a, nil
}
