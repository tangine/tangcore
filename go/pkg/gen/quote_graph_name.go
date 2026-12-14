//ff:func feature=tango type=codegen control=sequence
//ff:what quoteGraphName — renders the case graph name literal
package gen

import "strconv"

// quoteGraphName renders the case graph name
// toulmin.NewGraph expects, as a quoted Go string literal.
func quoteGraphName(caseName string) string {
	return strconv.Quote(caseName)
}
