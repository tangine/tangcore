//ff:type feature=cli type=model
//ff:what usageError — marks a command-line usage mistake (bad arg count, unknown flag/command) for exit code 2
package tangocli

// usageError wraps an error caused by how tango was invoked rather than by the
// input document: a wrong positional-argument count, an unknown or malformed
// flag, or an unknown subcommand. Execute prints the offending command's usage
// block after such an error and exits with status 2.
type usageError struct {
	err error
}
