package web

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"github.com/zanyoats/kukicha/internal/usecase/command"
	"github.com/zanyoats/kukicha/internal/usecase/query"
)

type amendmentsViewModel struct {
	EyeBrow, Heading string
	URLs             URLs
	Albums           []query.AmendedAlbum
	Album            *query.AlbumAmendments
}

func (c *webRouter) showAmendments(w http.ResponseWriter, r *http.Request) {
	model := amendmentsViewModel{EyeBrow: "Settings", Heading: "Metadata Amendments", URLs: c.urls}
	if r.URL.Query().Has("album_id") {
		id, err := parseAlbumID(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		album, err := query.LoadAlbumAmendments(r.Context(), c.db, id)
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			internalServerError(w, "load album amendments", "error", err)
			return
		}
		model.EyeBrow = album.Artist
		model.Heading = album.OriginalTitle
		model.Album = &album
	} else {
		albums, err := query.AmendedAlbums(r.Context(), c.db)
		if err != nil {
			internalServerError(w, "list amended albums", "error", err)
			return
		}
		model.Albums = albums
	}
	renderPage(w, c.renderer, "amendments.gohtml", model)
}

func (c *webRouter) saveAmendments(w http.ResponseWriter, r *http.Request) {
	var input struct {
		AlbumID int64                    `json:"album_id"`
		Title   *string                  `json:"title"`
		Tracks  []command.TrackAmendment `json:"tracks"`
	}
	if !decodeJSONRequest(w, r, &input) {
		return
	}
	if input.AlbumID <= 0 || input.Title == nil || len(input.Tracks) == 0 {
		apiError(w, http.StatusBadRequest, "Supply the album ID, title field and complete track list.")
		return
	}
	err := command.SaveAmendments(r.Context(), c.db, input.AlbumID, *input.Title, input.Tracks)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, sql.ErrNoRows):
		apiError(w, http.StatusNotFound, "Album unavailable.")
	case errors.Is(err, command.ErrAmendmentTitle), errors.Is(err, command.ErrAmendmentNumber):
		apiError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, command.ErrAmendmentTracks):
		apiError(w, http.StatusConflict, err.Error())
	default:
		slog.ErrorContext(r.Context(), "save album amendments", "error", err)
		apiError(w, http.StatusInternalServerError, "Unable to save amendments.")
	}
}
