-- +goose Up
create table if not exists genres (
    id bigserial primary key,
    name varchar not null unique,
    created_at timestamptz not null default now()
);

-- +goose Down
drop table if exists genres;
