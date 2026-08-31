-- +goose Up
-- See the sqlite3 counterpart for the reasoning behind the soft entity_id
-- references and the ON DELETE choices.

ALTER TABLE "tasks" ADD COLUMN IF NOT EXISTS "cost" double precision NOT NULL DEFAULT 0;
ALTER TABLE "tasks" ADD COLUMN IF NOT EXISTS "parent_task_id" uuid NULL;

ALTER TABLE "tasks" DROP CONSTRAINT IF EXISTS "tasks_parent";
ALTER TABLE "tasks" ADD CONSTRAINT "tasks_parent"
    FOREIGN KEY ("parent_task_id") REFERENCES "tasks" ("id") ON UPDATE NO ACTION ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS "task_group_id_parent_task_id" ON "tasks" ("group_id", "parent_task_id");

CREATE TABLE IF NOT EXISTS "task_dependencies" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "task_id" uuid NOT NULL,
    "depends_on_task_id" uuid NOT NULL,
    "group_id" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "task_dependencies_tasks" FOREIGN KEY ("task_id") REFERENCES "tasks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT "task_dependencies_depends_on" FOREIGN KEY ("depends_on_task_id") REFERENCES "tasks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT "task_dependencies_groups" FOREIGN KEY ("group_id") REFERENCES "groups" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS "task_dependency_group_id" ON "task_dependencies" ("group_id");
CREATE INDEX IF NOT EXISTS "task_dependency_task_id" ON "task_dependencies" ("task_id");
CREATE INDEX IF NOT EXISTS "task_dependency_depends_on_task_id" ON "task_dependencies" ("depends_on_task_id");
CREATE UNIQUE INDEX IF NOT EXISTS "task_dependency_group_task_depends_on" ON "task_dependencies" ("group_id", "task_id", "depends_on_task_id");

CREATE TABLE IF NOT EXISTS "task_part_requirements" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "task_id" uuid NOT NULL,
    "entity_id" uuid NOT NULL,
    "quantity" double precision NOT NULL DEFAULT 1,
    "group_id" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "task_part_requirements_tasks" FOREIGN KEY ("task_id") REFERENCES "tasks" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT "task_part_requirements_groups" FOREIGN KEY ("group_id") REFERENCES "groups" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS "task_part_requirement_group_id" ON "task_part_requirements" ("group_id");
CREATE INDEX IF NOT EXISTS "task_part_requirement_task_id" ON "task_part_requirements" ("task_id");
CREATE UNIQUE INDEX IF NOT EXISTS "task_part_requirement_group_task_entity" ON "task_part_requirements" ("group_id", "task_id", "entity_id");

CREATE TABLE IF NOT EXISTS "task_part_usages" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "task_completion_id" uuid NOT NULL,
    "entity_id" uuid NOT NULL,
    "quantity" double precision NOT NULL DEFAULT 1,
    "group_id" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "task_part_usages_task_completions" FOREIGN KEY ("task_completion_id") REFERENCES "task_completions" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT "task_part_usages_groups" FOREIGN KEY ("group_id") REFERENCES "groups" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS "task_part_usage_group_id" ON "task_part_usages" ("group_id");
CREATE INDEX IF NOT EXISTS "task_part_usage_task_completion_id" ON "task_part_usages" ("task_completion_id");

-- +goose Down
DROP TABLE IF EXISTS "task_part_usages";
DROP TABLE IF EXISTS "task_part_requirements";
DROP TABLE IF EXISTS "task_dependencies";
DROP INDEX IF EXISTS "task_group_id_parent_task_id";
ALTER TABLE "tasks" DROP CONSTRAINT IF EXISTS "tasks_parent";
ALTER TABLE "tasks" DROP COLUMN IF EXISTS "parent_task_id";
ALTER TABLE "tasks" DROP COLUMN IF EXISTS "cost";
