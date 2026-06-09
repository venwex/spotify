-- +goose Up
create table if not exists playlist_tracks (
    playlist_id bigint not null references playlists(id) on delete cascade,
    track_id bigint not null references tracks(id) on delete restrict,
    added_at timestamptz not null default now(),

    primary key (playlist_id, track_id)
);

-- +goose Down
drop table if exists playlist_tracks;
