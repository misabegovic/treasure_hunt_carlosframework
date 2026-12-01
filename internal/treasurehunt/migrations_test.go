package treasurehunt_test

import (
	"strings"
	"testing"

	"amadan.net/rastrillo/rastrillo/migrate/modeldiff"

	"treasurehunt/internal/treasurehunt"
)

// Schema, not BootSchema: Models has no subsystem tables.
func TestModelsMatchMigrations(t *testing.T) {
	t.Parallel()
	changes, err := modeldiff.Generate(t.Context(),
		treasurehunt.Schema.All(),
		treasurehunt.Models)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) == 0 {
		return
	}
	var message strings.Builder
	message.WriteString("models and migrations disagree:\n")
	for _, change := range changes {
		message.WriteString("  " + strings.TrimSpace(change.SQL) + "\n")
	}
	t.Fatal(message.String() + "\nrun: rastrillo migration generate")
}
