//ff:func feature=cli type=command control=sequence
//ff:what Execute — runs the tango CLI with args and returns the process exit code
package tangocli

import "io"

// Execute runs the tango command tree on args (without the program name),
// writing command output to stdout and diagnostics to stderr, and returns the
// process exit code: 0 on success (warnings only), 1 when the input document
// is invalid or cannot be read/written, 2 on a usage mistake (wrong argument
// count, unknown flag or subcommand), 3 on an internal error (a recovered
// panic — a tango bug). Each error is printed exactly once; the usage block is
// shown only for usage mistakes.
func Execute(args []string, stdout, stderr io.Writer) (code int) {
	defer recoverInternal(stderr, &code)
	root := NewRootCmd()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	cmd, err := root.ExecuteC()
	return reportError(stderr, cmd, err)
}
