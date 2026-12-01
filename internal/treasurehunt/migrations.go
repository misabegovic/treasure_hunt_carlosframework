package treasurehunt

import (
	"embed"

	"amadan.net/rastrillo/rastrillo/apitoken"
	"amadan.net/rastrillo/rastrillo/migrate"
	"amadan.net/rastrillo/rastrillo/pow"
	"amadan.net/rastrillo/rastrillo/sessions"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Schema is this app's own migrations, which migration generate and
// check diff against Models. Never edit one that has shipped.
var Schema = migrate.MustFromFS(migrationFS, "treasurehunt").
	Declare(personal("users", "id")).
	Declare(shared("locations")).
	Declare(shared("hunts")).
	Declare(shared("clues")).
	Declare(personal("adventures", "user_id")).
	Declare(shared("teams")).
	Declare(personal("team_memberships", "user_id"))

// BootSchema is what boot applies. A subsystem's schema goes here, in the
// order it applies, and never in Schema: check would drop its tables.
var BootSchema = migrate.Merge(
	sessions.Schema, pow.Schema, apitoken.Schema, Schema)

func shared(table string) migrate.Data {
	return migrate.Data{Name: table, Key: []string{"id"},
		Kind: migrate.Shared}
}

// personal declares a table of one player's rows, found by its owner
// column and deleted with them.
func personal(table, owner string) migrate.Data {
	return migrate.Data{Name: table, Key: []string{"id"},
		Kind: migrate.Personal, Owner: migrate.UserID(owner),
		Erase: migrate.EraseRow, Export: true}
}
