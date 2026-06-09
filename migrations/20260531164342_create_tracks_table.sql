-- +goose Up
create table if not exists tracks (
    id bigserial primary key,
    title varchar(255) not null,

    artist_id bigint not null references artists(id) on delete restrict,
    album_id bigint not null references albums(id) on delete restrict,
    genre_id bigint not null references genres(id) on delete restrict,

    duration int not null check (duration > 0),
    source varchar(255) not null,

    is_active bool not null default true,
    is_deleted bool not null default false,

    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

-- +goose Down
drop table if exists tracks;
