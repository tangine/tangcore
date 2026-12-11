//ff:type feature=tango type=parser
//ff:what section — the raw content lines of one `## tango:X` section
package parser

// section holds the raw content lines belonging to one `## tango:<Name>`
// heading, up to (but excluding) the next heading of any level or EOF.
type section struct {
	Name       string
	HeaderLine int      // 1-based line number of the "## tango:Name" heading
	Lines      []string // content lines (may be empty)
	LineOffset int      // 1-based line number of Lines[0]
}
