-- +goose Up
-- See the sqlite3 counterpart for the reasoning on user_id and expires_at.
CREATE TABLE IF NOT EXISTS "crew_qualifications" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "user_id" uuid NOT NULL,
    "qualification_id" uuid NOT NULL,
    "granted_at" timestamptz NOT NULL,
    "expires_at" timestamptz NULL,
    "notes" text NULL,
    "group_id" uuid NOT NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "crew_qualifications_qualifications" FOREIGN KEY ("qualification_id") REFERENCES "qualifications" ("id") ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT "crew_qualifications_groups" FOREIGN KEY ("group_id") REFERENCES "groups" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS "crew_qualification_group_id" ON "crew_qualifications" ("group_id");
CREATE INDEX IF NOT EXISTS "crew_qualification_group_id_user_id" ON "crew_qualifications" ("group_id", "user_id");
CREATE UNIQUE INDEX IF NOT EXISTS "crew_qualification_group_user_qualification" ON "crew_qualifications" ("group_id", "user_id", "qualification_id");

-- +goose Down
DROP TABLE IF EXISTS "crew_qualifications";
