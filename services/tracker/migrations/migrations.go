// Package migrations holds the database schema as goose SQL files.
package migrations

import "embed"

// FS contains every .sql file in this folder. The go:embed directive below
// copies them into the compiled binary, so the deployed service needs no
// separate files. The comment is an instruction to the compiler, not just a note.
//
//go:embed *.sql
var FS embed.FS
