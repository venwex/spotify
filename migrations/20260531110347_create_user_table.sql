-- +goose Up
create table if not exists users (
    id bigserial primary key,
    email varchar unique not null,
    username varchar unique not null,
    password_hash varchar not null,
    role varchar not null default 'user',
    subscription_type varchar not null default 'free',
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

-- +goose Down
drop table if exists users cascade;
