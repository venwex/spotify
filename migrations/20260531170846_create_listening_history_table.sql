-- +goose Up
create table if not exists listening_history (
    id bigserial primary key,
    user_id bigint not null references users(id) on delete cascade,
    track_id bigint not null references tracks(id) on delete restrict,
    listened_at timestamptz not null default now()
);

-- +goose Down
drop table if exists listening_history;