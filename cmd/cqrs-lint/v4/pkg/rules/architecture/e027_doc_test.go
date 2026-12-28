package architecture_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// Documentation is never executed SQL. Measured on the fleet (2026-12-28):
// the long description of a rebuild command in file-and-image-renamer
// quotes the manual ritual the command replaces, "DELETE FROM
// meta_planned_file_views; restart the watcher". The three shapes that
// carry documentation stay silent; a statement beside it still reports.

// e027DocCommandSrc documents a command through option calls.
const e027DocCommandSrc = `package rebuild

import "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

// New builds the rebuild command.
func New() *cmdguard.Command {
	return cmdguard.New(
		"rebuild-projection",
		cmdguard.WithShort("Reset the file_views projection and replay the journal into it"),
		cmdguard.WithLong(` + "`" + `Drops the file_views read model and its checkpoint, then replays the whole
event journal into a fresh projection.

This replaces the hand-run sqlite3 ritual (DELETE FROM cqrs_checkpoints;
DELETE FROM meta_planned_file_views; restart the watcher): no manual SQL.` + "`" + `),
	)
}`

// e027DocAssignmentSrc documents a command through field assignments.
const e027DocAssignmentSrc = `package rebuild

// reset is the rebuild command.
var reset = &Command{}

func init() {
	reset.Long = "Replaces the ritual: DELETE FROM meta_planned_file_views; restart the watcher"
	reset.Short = "Reset the projection"
	_ = reset
}`

// e027DocFlagSrc documents a flag through a composite literal key.
const e027DocFlagSrc = `package rebuild

// Flag is one command-line flag.
type Flag struct {
	Name        string
	Description string
}

// Flags are the flags of the rebuild command.
var Flags = []Flag{
	{Name: "force", Description: "skips the DELETE FROM meta_planned_file_views step"},
}
`

// e027DocBesideSQLSrc documents a command and also holds a real statement.
const e027DocBesideSQLSrc = `package rebuild

import "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

// DB executes statements.
type DB interface {
	Exec(query string) (int64, error)
}

// New builds the rebuild command.
func New(db DB) *cmdguard.Command {
	return cmdguard.New(
		"rebuild-projection",
		cmdguard.WithLong("Replaces the ritual: DELETE FROM meta_planned_file_views; restart the watcher"),
		cmdguard.WithRun(func() error {
			_, err := db.Exec("DELETE FROM meta_planned_file_views")

			return err
		}),
	)
}`

// The long description of a command quotes the SQL it replaces: silent.
func TestE027_SilentOnACommandDescription(t *testing.T) {
	t.Parallel()

	e027AssertSilent(t, map[string]string{"rebuild.go": e027DocCommandSrc})
}

// A description assigned to a command's Long and Short fields: silent.
func TestE027_SilentOnADescriptionAssignment(t *testing.T) {
	t.Parallel()

	e027AssertSilent(t, map[string]string{"reset.go": e027DocAssignmentSrc})
}

// A flag's Description value in a composite literal: silent.
func TestE027_SilentOnAFlagDescription(t *testing.T) {
	t.Parallel()

	e027AssertSilent(t, map[string]string{"flags.go": e027DocFlagSrc})
}

// A statement beside the documentation reports once, anchored at the
// statement's literal and not at the description.
func TestE027_FiresOnTheStatementBesideADescription(t *testing.T) {
	t.Parallel()

	findings := e027Findings(t, e027AppPkgPath, map[string]string{"rebuild.go": e027DocBesideSQLSrc})
	ruletest.AssertRule(t, findings, "E027", 1)

	if len(findings) != 1 {
		return
	}

	e027AssertAnchor(t, findings[0], e027DocBesideSQLSrc, `"DELETE FROM meta_planned_file_views")`)
	e027AssertShape(t, findings[0], "meta_planned_file_views")
}
