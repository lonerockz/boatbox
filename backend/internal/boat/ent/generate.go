// Package ent holds the generated Boatbox crew/task domain client.
//
// This is deliberately a SEPARATE ent package from
// github.com/sysadminsmedia/homebox/backend/internal/data/ent. Adding our tables
// to the upstream package would regenerate ~22,500 lines of code we share with
// upstream (mutation.go alone is 17k), turning every merge into a conflict.
//
// The two clients run against the same *sql.DB — see setupBoatDomain in
// backend/app/api/boat.go — so both domains live in one file and one backup.
// Cross-domain references (user_id, group_id, entity_id) are plain UUIDs with
// no foreign keys; that is the price of the isolation and it is deliberate.
//
// `task db:generate` runs `go generate ./...` from backend/internal/, which is
// recursive, so this file is picked up with no Taskfile change.
package ent

//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate ./schema
