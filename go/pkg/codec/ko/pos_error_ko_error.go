//ff:func feature=tangdown type=parser control=sequence
//ff:what posErrorKo.Error — render the diagnostic as "path:line: message"
package ko

import "fmt"

// Error renders the diagnostic as "path:line: message".
func (e *posErrorKo) Error() string {
	return fmt.Sprintf("%s:%d: %s", e.Path, e.Line, e.Msg)
}
