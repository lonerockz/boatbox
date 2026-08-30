-- +goose Up
-- Crew qualifications: a capability a crew member can be signed off on.
-- See the sqlite3 counterpart for why group_id carries a real foreign key.
CREATE TABLE IF NOT EXISTS "qualifications" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "name" character varying NOT NULL,
    "description" character varying NULL,
    "group_id" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "qualifications_groups" FOREIGN KEY ("group_id") REFERENCES "groups" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS "qualification_group_id" ON "qualifications" ("group_id");

-- One "Diesel Engine" per boat. Duplicates would silently split assignments.
CREATE UNIQUE INDEX IF NOT EXISTS "qualification_group_id_name" ON "qualifications" ("group_id", "name");

-- +goose Down
DROP TABLE IF EXISTS "qualifications";
