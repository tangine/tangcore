//ff:func feature=cli type=command control=sequence
//ff:what NewCheckCustomCmd — creates the tango check custom subcommand (Go host functions against the function contract, pkg/custom)
package tangocli

import "github.com/spf13/cobra"

// NewCheckCustomCmd returns the "check custom" subcommand: check the Go host
// functions (rule and do) under PATH, "." when omitted, against the function
// contract with pkg/custom, printing one TS-coded diagnostic per line.
func NewCheckCustomCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "custom [PATH]",
		Short: "Check Go host functions (rule, do) against the function contract",
		Long: `Check the Go host functions (rule and do) under PATH against the function
contract: Go syntax, package rules, the var Funcs = toulmin.Registry{...}
registration (every exported rule or do function registered, every entry a
rule or do function of the package, Usage valid) and the target's own rule.
Only go/parser is used: nothing is built or run.

PATH ("." when omitted) is a folder: one Go package, or a tree of packages
read recursively. A yongol specs folder (it holds manifest.yaml) stands for
its internal/ folder, which gets the specs layout rules too.

Standard modules are identified by the nearest go.mod above PATH. Their
functions may not access SQL databases (TSV-012 imports, TSV-013
interface.yaml contracts). Only the separate tangomodel/go/duckdb SQL
model may import database/sql and its DuckDB driver. Custom functions,
including specs/internal, may not do I/O (TSV-011).

Every diagnostic is one line on stdout, sorted by file, line, column and
code, followed by a count:

  file:line:col: CODE [level]: message
  check N, lint M

CODE is TSP-NNN (parse) or TSV-NNN (validate), level check; TSL-NNN would
be lint. With a check diagnostic the exit status is 1.`,
		Args: usageArgs(cobra.MaximumNArgs(1)),
		RunE: runCheckCustom,
	}
}
