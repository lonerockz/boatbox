-- +goose Up
-- Tasks: work to be done aboard, optionally about a piece of gear and
-- optionally gated on a qualification.
--
-- entity_id and assigned_user_id are SOFT references to upstream's `entities`
-- and `users` tables. No foreign key on purpose: archiving a winch or removing
-- a crew member must not silently delete the work list or the ship's record.
-- group_id does carry a real FK — a deleted boat should take its tasks with it.
create table if not exists tasks
(
    id                        uuid     not null
        primary key,
    created_at                datetime not null,
    updated_at                datetime not null,
    title                     text     not null,
    description               text,
    status                    text     default 'open'   not null
        check (status in ('open', 'in_progress', 'blocked', 'done', 'cancelled')),
    priority                  text     default 'normal' not null
        check (priority in ('low', 'normal', 'high')),
    due_date                  datetime,
    completed_at              datetime,
    entity_id                 uuid,
    assigned_user_id          uuid,
    required_qualification_id uuid
        constraint tasks_qualifications
            references qualifications
            on delete set null,
    group_id                  uuid     not null
        constraint tasks_groups
            references groups
            on delete cascade
);

create index if not exists task_group_id
    on tasks (group_id);

-- The work-list query: open tasks for this boat, soonest first.
create index if not exists task_group_id_status_due_date
    on tasks (group_id, status, due_date);

-- "what am I on the hook for"
create index if not exists task_group_id_assigned_user_id
    on tasks (group_id, assigned_user_id);

-- Completion history. A recurring task is completed many times, and the record
-- of who serviced what outlives the task itself.
create table if not exists task_completions
(
    id                   uuid     not null
        primary key,
    created_at           datetime not null,
    updated_at           datetime not null,
    task_id              uuid     not null
        constraint task_completions_tasks
            references tasks
            on delete cascade,
    completed_by_user_id uuid,
    completed_at         datetime not null,
    notes                text,
    group_id             uuid     not null
        constraint task_completions_groups
            references groups
            on delete cascade
);

create index if not exists task_completion_group_id
    on task_completions (group_id);

create index if not exists task_completion_task_id
    on task_completions (task_id);

-- +goose Down
drop table if exists task_completions;
drop table if exists tasks;
