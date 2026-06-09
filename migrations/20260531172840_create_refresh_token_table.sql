-- +goose Up
create table if not exists refresh_token (
    id bigserial primary key,
    user_id bigint not null references users(id) on delete cascade,
    token_hash varchar(255) not null unique,
    expires_at timestamptz not null,
    created_at timestamptz not null default now(),
    revoked_at timestamptz null
);
-- +goose Down
drop table if exists refresh_token;