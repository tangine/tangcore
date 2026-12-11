//ff:func feature=cli type=command control=sequence
//ff:what NewCheckMdCmd — creates the tango check md subcommand (TANGO documents: one file, or every package under a directory)
package tangocli

import "github.com/spf13/cobra"

// NewCheckMdCmd returns the "check md" subcommand: check one TANGO document
// file (.md or .geul) with the single-document rules, or every TANGO package
// under a directory with the package rules, printing one coded diagnostic per
// line.
func NewCheckMdCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "md <file.md|file.geul|dir>",
		Short: "Check a TANGO document, or every TANGO package under a directory",
		Long: `Check a TANGO document file, or every TANGO package under a directory.

A file path checks only that file, as a package of one document (the
single-document rules): a .md is parsed in the language of its "## tango:"
section headers (Korean or English), a .geul is read with its tiling verified.
The file is validated, linted, and — when it has no error — its aliased calls
are checked against the Funcs registries of the Go packages it calls.

A directory path checks everything under it, recursively: every directory
holding TANGO documents (.md with a "## tango:" section header, or .geul; a
.geul beside its .md source is not read twice) is one TANGO package and gets
the package check (the single-document rules for each document, run knowing
its package, plus the package rules). The Funcs check runs on the documents
of every package without errors. Directories without TANGO documents and
non-TANGO files are skipped. A .tgignore in the given directory (only there)
leaves directories out of the walk, in gitignore syntax; a checked document
whose See names a left-out package is an error (TGV-039). A file named
directly is checked whatever .tgignore says.

Every diagnostic is one line on stderr, warnings and errors alike, sorted by
path, then line, then column:

  path:line:col: CODE severity: message

CODE is TGP-NNN (parse), TGV-NNN (validate) or TGL-NNN (lint, a warning);
line and col are 1-based, 0 when unknown. The Funcs check reports in the
same form (TGV-033 to TGV-037). With no error "ok" is
printed to stdout and the exit status is 0 (warnings alone succeed); with an
error the exit status is 1.`,
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: runCheck,
	}
}
