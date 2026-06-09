-- +goose Up
create table if not exists albums (
    id bigserial primary key,
    title varchar(255) not null,
    artist_id bigint not null references artists(id) on delete cascade,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

-- +goose Down
drop table if exists albums;