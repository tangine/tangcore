//ff:func feature=cli type=command control=sequence
//ff:what main — tango CLI entrypoint
package main

import (
	"os"

	"github.com/toulminhq/tangocore/go/internal/tangocli"
)

// main runs the tango CLI and exits with its status: 0 success (warnings
// only), 1 invalid input document or I/O failure, 2 usage mistake, 3 internal
// error (a recovered panic).
func main() {
	os.Exit(tangocli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
