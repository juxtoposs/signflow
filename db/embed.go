// Package db embeds the migrations into the binary.
package db

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS
