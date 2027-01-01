package migrations

import "embed"

// FS contains the SQL migrations applied at backend startup.
//
//go:embed *.sql
var FS embed.FS
