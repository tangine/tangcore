//ff:func feature=cli type=command control=sequence
//ff:what NewGenCmd — creates the tango gen subcommand
package tangocli

import "github.com/spf13/cobra"

// NewGenCmd returns the "gen" subcommand: check a directory, a .md or a .geul
// like tango check md and, with no error, generate it for the --target.
func NewGenCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "gen <dir|file> --target go -o <out>",
		Short: "Check TANGO documents and generate Go code from them",
		Long: `Check a directory, a .md or a .geul document the way "tango check md" does
(document rules, package rules and the Funcs check) and, when no diagnostic is
an error, generate code for --target (-t), which is required; the only target
is "go".

A directory is walked like "tango check md <dir>": every directory under it that
holds TANGO documents is one package, and a .tgignore in it (only there, in
gitignore syntax) leaves directories out. Each package is generated into its own
folder under -o, at the same place relative to the input directory: one .go
per document (named after the document file) and the package helper file
tango_helpers.go. A .md file generates the package of its directory into -o.
Only these files are written: a file of the same name is overwritten, other
files under -o are left as they are and nothing is deleted.

A .geul file generates that one document (helpers inline): to stdout without
-o, or to <out>/<name>.go with -o, which is a folder (an -o ending in .go is
an error).

With an error diagnostic nothing is generated: the diagnostics are printed
as "tango check md" prints them and the exit status is 1. Warnings are printed
to stderr and generation goes on.`,
		Args: usageArgs(cobra.ExactArgs(1)),
		RunE: runGen,
	}
	cmd.Flags().StringP("target", "t", "", `code target (required; supported: "go")`)
	cmd.Flags().StringP("out", "o", "", "output folder (a .geul may omit it to print to stdout)")
	return cmd
}
