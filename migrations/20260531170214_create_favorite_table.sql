-- +goose Up
create table if not exists favorites (
    user_id bigint not null references users(id) on delete cascade,
    track_id bigint not null references tracks(id) on delete cascade,

    is_deleted bool not null default false,
    created_at timestamptz not null default now(),

    primary key (user_id, track_id)
);

-- +goose Down
drop table if exists favorites cascade;
