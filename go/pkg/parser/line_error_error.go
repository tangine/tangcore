//ff:func feature=tangdown type=parser control=sequence
//ff:what lineError.Error — render a diagnostic as "path:line: message"
package parser

import "fmt"

// Error implements the error interface as "path:line: message".
func (e *lineError) Error() string {
	return fmt.Sprintf("%s:%d: %s", e.Path, e.Line, e.Msg)
}
