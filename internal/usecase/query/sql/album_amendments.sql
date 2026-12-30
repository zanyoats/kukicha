-- Read original tags and saved amendments independently of the last rebuild.
SELECT a.first_artist, json_extract(ids.album_key, '$[0]'), COALESCE(album_edit.title, ''),
    t.id, t.stem || t.ext, COALESCE(json_extract(t.track_metadata, '$.title'), ''),
    NULLIF(json_extract(t.track_metadata, '$.track_number'), 0),
    NULLIF(json_extract(t.track_metadata, '$.disc_number'), 0),
    COALESCE(edit.title, ''), edit.track_number, edit.disc_number
FROM available_library_tracks t
JOIN library_albums a ON a.id = t.album_id
JOIN library_album_ids ids ON ids.id = a.id
LEFT JOIN album_amendments album_edit ON album_edit.album_key = ids.album_key
LEFT JOIN track_amendments edit ON edit.track_id = t.id
WHERE t.album_id = ?
ORDER BY COALESCE(t.disc_number, 1), t.track_number IS NULL, t.track_number, t.path, t.id;
