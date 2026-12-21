//ff:type feature=tangdown type=parser
//ff:what Section — one `## tangdown:<Name>` section: verbatim name, header span and line, and content lines
package scan

// Section is one `## tangdown:<Name>` block found by ScanSections. Name is the
// raw heading name (locale canonicalization is the codec's job). HeaderSpan
// covers the heading line's raw bytes and HeaderNo is its 1-based line number;
// Lines are the content lines up to (but excluding) the next unfenced heading
// of any level or EOF.
type Section struct {
	Name       string
	HeaderSpan Span
	HeaderNo   int
	Lines      []Line
}
