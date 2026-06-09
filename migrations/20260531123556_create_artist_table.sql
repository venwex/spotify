-- +goose Up
create table if not exists artists (
    id bigserial primary key,
    name varchar(255) not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);
-- +goose Down
drop table if exists artists;