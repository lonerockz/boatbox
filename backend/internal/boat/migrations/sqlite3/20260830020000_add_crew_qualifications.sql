-- +goose Up
-- Which crew member holds which qualification, and until when.
--
-- expires_at NULL means it never lapses. user_id is a soft reference to
-- upstream's users table (no FK, same reasoning as tasks.assigned_user_id).
create table if not exists crew_qualifications
(
    id               uuid     not null
        primary key,
    created_at       datetime not null,
    updated_at       datetime not null,
    user_id          uuid     not null,
    qualification_id uuid     not null
        constraint crew_qualifications_qualifications
            references qualifications
            on delete cascade,
    granted_at       datetime not null,
    expires_at       datetime,
    notes            text,
    group_id         uuid     not null
        constraint crew_qualifications_groups
            references groups
            on delete cascade
);

create index if not exists crew_qualification_group_id
    on crew_qualifications (group_id);

create index if not exists crew_qualification_group_id_user_id
    on crew_qualifications (group_id, user_id);

-- One record per crew member per qualification; renewals update in place so
-- "is this person current?" has a single answer.
create unique index if not exists crew_qualification_group_user_qualification
    on crew_qualifications (group_id, user_id, qualification_id);

-- +goose Down
drop table if exists crew_qualifications;
