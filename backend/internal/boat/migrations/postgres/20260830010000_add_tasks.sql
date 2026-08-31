-- +goose Up
-- See the sqlite3 counterpart for why entity_id and assigned_user_id carry no
-- foreign key.
CREATE TABLE IF NOT EXISTS "tasks" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "title" character varying NOT NULL,
    "description" text NULL,
    "status" character varying NOT NULL DEFAULT 'open'
        CHECK ("status" IN ('open', 'in_progress', 'blocked', 'done', 'cancelled')),
    "priority" character varying NOT NULL DEFAULT 'normal'
        CHECK ("priority" IN ('low', 'normal', 'high')),
    "due_date" timestamptz NULL,
    "completed_at" timestamptz NULL,
    "entity_id" uuid NULL,
    "assigned_user_id" uuid NULL,
    "required_qualification_id" uuid NULL,
    "group_id" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "tasks_qualifications" FOREIGN KEY ("required_qualification_id") REFERENCES "qualifications" ("id") ON UPDATE NO ACTION ON DELETE SET NULL,
    CONSTRAINT "tasks_groups" FOREIGN KEY ("group_id") REFERENCES "groups" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS "task_group_id" ON "tasks" ("group_id");
CREATE INDEX IF NOT EXISTS "task_group_id_status_due_date" ON "tasks" ("group_id", "status", "due_date");
CREATE INDEX IF NOT EXISTS "task_group_id_assigned_user_id" ON "tasks" ("group_id", "assigned_user_id");

CREATE TABLE IF NOT EXISTS "task_completions" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "task_id" uuid NOT NULL,
    "completed_by_user_id" uuid NULL,
    "completed_at" timestamptz NOT NULL,
    "notes" text NULL,
    "group_id" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "task_completions_tasks" FOREIGN KEY ("task_id") REFERENCES "tasks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT "task_completions_groups" FOREIGN KEY ("group_id") REFERENCES "groups" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS "task_completion_group_id" ON "task_completions" ("group_id");
CREATE INDEX IF NOT EXISTS "task_completion_task_id" ON "task_completions" ("task_id");

-- +goose Down
DROP TABLE IF EXISTS "task_completions";
DROP TABLE IF EXISTS "tasks";
