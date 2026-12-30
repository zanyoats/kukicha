WITH amended AS (
    SELECT ids.id FROM album_amendments a
    JOIN library_album_ids ids USING (album_key)
    UNION
    SELECT t.album_id FROM track_amendments a
    JOIN available_library_tracks t ON t.id = a.track_id
)
SELECT a.id, a.first_artist, json_extract(ids.album_key, '$[0]'), COALESCE(edits.title, '')
FROM amended
JOIN available_library_albums a ON a.id = amended.id
JOIN library_album_ids ids ON ids.id = a.id
LEFT JOIN album_amendments edits USING (album_key)
ORDER BY a.first_artist, a.album COLLATE NOCASE, a.id;
