//ff:func feature=tangdown type=util control=sequence
//ff:what errAtLineOnly — wraps one already-formatted violation line as an error for errLine
package validate

import "errors"

// errAtLineOnly turns one line of a multi-violation message back into an
// error so tests can read its line with errLine.
func errAtLineOnly(line string) error { return errors.New(line) }
