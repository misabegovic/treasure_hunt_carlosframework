package treasurehunt_test

import (
	"testing"

	"amadan.net/rastrillo/rastrillo/audit"

	"treasurehunt/internal/treasurehunt"
)

// A table nobody declared is one erasure and export never reach.
func TestTablesAreDeclared(t *testing.T) {
	t.Parallel()
	audit.CheckSchema(t, treasurehunt.BootSchema)
}
