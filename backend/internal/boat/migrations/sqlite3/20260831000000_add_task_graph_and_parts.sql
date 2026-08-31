-- +goose Up
-- Unifies work items on `tasks`: sub-tasks, ordering dependencies, and stores.

-- Absorbed from upstream's maintenance_entry, the one field it had that we did
-- not. We are retiring that feature in favour of tasks.
alter table tasks add column cost real not null default 0;

-- Sub-tasks are a plain parent/child link. NULL means top-level.
-- ON DELETE SET NULL promotes children rather than destroying them: losing real
-- work because a grouping was tidied up would be worse than an orphan.
alter table tasks add column parent_task_id uuid
    constraint tasks_parent
        references tasks
        on delete set null;

create index if not exists task_group_id_parent_task_id
    on tasks (group_id, parent_task_id);

-- Ordering between tasks. Advisory: an unmet prerequisite shows a task as
-- blocked but never refuses completion. Cycles are rejected in the service
-- layer - SQL cannot express the constraint, and a cycle would make the blocked
-- calculation non-terminating.
create table if not exists task_dependencies
(
    id                 uuid     not null
        primary key,
    created_at         datetime not null,
    updated_at         datetime not null,
    task_id            uuid     not null
        constraint task_dependencies_tasks
            references tasks
            on delete cascade,
    depends_on_task_id uuid     not null
        constraint task_dependencies_depends_on
            references tasks
            on delete cascade,
    group_id           uuid     not null
        constraint task_dependencies_groups
            references groups
            on delete cascade
);

create index if not exists task_dependency_group_id
    on task_dependencies (group_id);
create index if not exists task_dependency_task_id
    on task_dependencies (task_id);
create index if not exists task_dependency_depends_on_task_id
    on task_dependencies (depends_on_task_id);
create unique index if not exists task_dependency_group_task_depends_on
    on task_dependencies (group_id, task_id, depends_on_task_id);

-- Parts a job is expected to need. The plan, not the record.
-- entity_id is a SOFT reference to upstream's entities table: archiving a spare
-- must not silently delete the plan for a job that still needs it.
create table if not exists task_part_requirements
(
    id         uuid     not null
        primary key,
    created_at datetime not null,
    updated_at datetime not null,
    task_id    uuid     not null
        constraint task_part_requirements_tasks
            references tasks
            on delete cascade,
    entity_id  uuid     not null,
    quantity   real     not null default 1,
    group_id   uuid     not null
        constraint task_part_requirements_groups
            references groups
            on delete cascade
);

create index if not exists task_part_requirement_group_id
    on task_part_requirements (group_id);
create index if not exists task_part_requirement_task_id
    on task_part_requirements (task_id);
create unique index if not exists task_part_requirement_group_task_entity
    on task_part_requirements (group_id, task_id, entity_id);

-- What was ACTUALLY consumed, on one occasion. Hangs off the completion, not
-- the task: a recurring job completed five times has five independent records.
-- Deliberately allowed to disagree with the requirement above.
create table if not exists task_part_usages
(
    id                 uuid     not null
        primary key,
    created_at         datetime not null,
    updated_at         datetime not null,
    task_completion_id uuid     not null
        constraint task_part_usages_task_completions
            references task_completions
            on delete cascade,
    entity_id          uuid     not null,
    quantity           real     not null default 1,
    group_id           uuid     not null
        constraint task_part_usages_groups
            references groups
            on delete cascade
);

create index if not exists task_part_usage_group_id
    on task_part_usages (group_id);
create index if not exists task_part_usage_task_completion_id
    on task_part_usages (task_completion_id);

-- +goose Down
drop table if exists task_part_usages;
drop table if exists task_part_requirements;
drop table if exists task_dependencies;
drop index if exists task_group_id_parent_task_id;
-- SQLite cannot drop a column with a constraint on older versions; recreating
-- the table is out of scope for a down migration we do not expect to run.
