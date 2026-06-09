-- +goose Up
create table if not exists playlists (
    id bigserial primary key,
    user_id bigint not null references users(id) on delete cascade,

    title varchar not null,
    description text not null default '',

    is_deleted bool not null default false,

    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

-- +goose Down
drop table if exists playlists cascade;
