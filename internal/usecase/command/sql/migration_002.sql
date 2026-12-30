-- Amendments belong to persistent identities. Rebuild replaces the library
-- rows and keeps both the original tags and these user-supplied values.
CREATE TABLE album_amendments (
    album_key TEXT PRIMARY KEY REFERENCES library_album_ids(album_key),
    title TEXT NOT NULL CHECK (length(trim(title)) > 0)
) WITHOUT ROWID;

CREATE TABLE track_amendments (
    track_id INTEGER PRIMARY KEY REFERENCES library_track_ids(id),
    title TEXT CHECK (title IS NULL OR length(trim(title)) > 0),
    track_number INTEGER CHECK (track_number IS NULL OR track_number > 0),
    disc_number INTEGER CHECK (disc_number IS NULL OR disc_number > 0),
    CHECK (title IS NOT NULL OR track_number IS NOT NULL OR disc_number IS NOT NULL)
) STRICT;
