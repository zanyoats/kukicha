WITH
audio_tracks AS (
    SELECT
        album_key,
        root_pos,
        path,
        track_metadata,
        normalized_metadata
    FROM scan_tracks
    JOIN scan_track_normalized_metadata USING (root_pos, path)
),
album_values AS (
    SELECT album_key, root_pos, path, 'format' AS field, NULLIF(json_extract(track_metadata, '$.format'), '') AS value FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'album', NULLIF(json_extract(normalized_metadata, '$.album_display'), '') FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'disc_count', NULLIF(json_extract(track_metadata, '$.disc_count'), 0) FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'release_date', NULLIF(json_extract(track_metadata, '$.release_date'), '') FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'original_release_date', NULLIF(json_extract(track_metadata, '$.original_release_date'), '') FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'recorded_date', NULLIF(json_extract(track_metadata, '$.recorded_date'), '') FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'release_year', NULLIF(json_extract(track_metadata, '$.release_year'), 0) FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'original_release_year', NULLIF(json_extract(track_metadata, '$.original_release_year'), 0) FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'release_country', NULLIF(json_extract(track_metadata, '$.release_country'), '') FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'label', NULLIF(json_extract(track_metadata, '$.label'), '') FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'composer', NULLIF(json_extract(track_metadata, '$.composer'), '') FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'copyright', NULLIF(json_extract(track_metadata, '$.copyright'), '') FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'purchase_date', NULLIF(json_extract(track_metadata, '$.purchase_date'), '') FROM audio_tracks
    UNION ALL SELECT album_key, root_pos, path, 'is_compilation', json_extract(track_metadata, '$.is_compilation') FROM audio_tracks
),
ranked_album_values AS (
    SELECT
        album_key,
        field,
        value,
        ROW_NUMBER() OVER (
            PARTITION BY album_key, field
            ORDER BY COUNT(*) DESC, MIN(root_pos), MIN(path), value
        ) AS rank
    FROM album_values
    WHERE value IS NOT NULL
    GROUP BY album_key, field, value
),
album_artist_sort AS (
    -- Use the same canonical artists as build_library_album_artists.sql.
    -- Scanning guarantees at least one artist, including the unknown fallback.
    SELECT tracks.album_key, MIN(artists.artist COLLATE NOCASE) AS first_artist
    FROM audio_tracks AS tracks
    JOIN json_each(tracks.normalized_metadata, '$.mapped_album_artist_displays') AS displays
    JOIN library_artist_ids AS artists
        ON artists.artist = displays.value
    GROUP BY tracks.album_key
),
album_plays AS (
    -- Restore playback times when the library is rebuilt.
    SELECT tracks.album_key, MAX(scrobbles.played_at) AS played_at
    FROM audio_tracks AS tracks
    JOIN library_track_ids AS ids ON ids.path = tracks.path
    JOIN scrobbles ON scrobbles.track_id = ids.id
    GROUP BY tracks.album_key
),
album_keys AS (
    SELECT album_key
    FROM audio_tracks
    GROUP BY album_key
)
INSERT INTO library_albums (
    id,
    added_at,
    played_at,
    first_artist,
    format,
    album,
    disc_count,
    release_date,
    original_release_date,
    recorded_date,
    release_year,
    original_release_year,
    release_country,
    label,
    composer,
    copyright,
    purchase_date,
    is_compilation
)
SELECT
    ids.id,
    ids.timestamp,
    plays.played_at,
    artist_sort.first_artist,
    COALESCE(MAX(CASE WHEN field = 'format' THEN value END), :unknown_item),
    COALESCE(amendments.title, MAX(CASE WHEN field = 'album' THEN value END)),
    CAST(MAX(CASE WHEN field = 'disc_count' THEN value END) AS INTEGER),
    MAX(CASE WHEN field = 'release_date' THEN value END),
    MAX(CASE WHEN field = 'original_release_date' THEN value END),
    MAX(CASE WHEN field = 'recorded_date' THEN value END),
    CAST(MAX(CASE WHEN field = 'release_year' THEN value END) AS INTEGER),
    CAST(MAX(CASE WHEN field = 'original_release_year' THEN value END) AS INTEGER),
    MAX(CASE WHEN field = 'release_country' THEN value END),
    MAX(CASE WHEN field = 'label' THEN value END),
    MAX(CASE WHEN field = 'composer' THEN value END),
    MAX(CASE WHEN field = 'copyright' THEN value END),
    MAX(CASE WHEN field = 'purchase_date' THEN value END),
    CAST(MAX(CASE WHEN field = 'is_compilation' THEN value END) AS INTEGER)
FROM album_keys
JOIN library_album_ids AS ids
    ON ids.album_key = album_keys.album_key
LEFT JOIN album_amendments AS amendments ON amendments.album_key = ids.album_key
LEFT JOIN album_artist_sort AS artist_sort
    ON artist_sort.album_key = album_keys.album_key
LEFT JOIN album_plays AS plays
    ON plays.album_key = album_keys.album_key
LEFT JOIN ranked_album_values
    ON ranked_album_values.album_key = album_keys.album_key
    AND ranked_album_values.rank = 1
GROUP BY ids.id, album_keys.album_key
ON CONFLICT (id) DO UPDATE SET
    played_at = excluded.played_at,
    first_artist = excluded.first_artist,
    format = excluded.format,
    album = excluded.album,
    disc_count = excluded.disc_count,
    release_date = excluded.release_date,
    original_release_date = excluded.original_release_date,
    recorded_date = excluded.recorded_date,
    release_year = excluded.release_year,
    original_release_year = excluded.original_release_year,
    release_country = excluded.release_country,
    label = excluded.label,
    composer = excluded.composer,
    copyright = excluded.copyright,
    purchase_date = excluded.purchase_date,
    is_compilation = excluded.is_compilation;
