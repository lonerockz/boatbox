-- +goose Up
-- Crew qualifications: a capability a crew member can be signed off on.
--
-- group_id carries a real foreign key to upstream's `groups` table even though
-- ent does not model the edge (Group lives in the other ent package). Both
-- domains share one database file, so the constraint costs nothing and stops
-- orphaned rows when a group is deleted.
create table if not exists qualifications
(
    id          uuid     not null
        primary key,
    created_at  datetime not null,
    updated_at  datetime not null,
    name        text     not null,
    description text,
    group_id    uuid     not null
        constraint qualifications_groups
            references groups
            on delete cascade
);

create index if not exists qualification_group_id
    on qualifications (group_id);

-- One "Diesel Engine" per boat. Duplicates would silently split assignments.
create unique index if not exists qualification_group_id_name
    on qualifications (group_id, name);

-- +goose Down
drop table if exists qualifications;
