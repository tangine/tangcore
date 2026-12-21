//ff:type feature=tangdown type=model
//ff:what textAt — where an item's text sits in the source (line, byte column, length), so a suffix of it can be turned into a span
package parser

// textAt locates an item's text in the source: line is its 1-based line, col
// the 1-based byte column where it starts and n its length in bytes. A parser
// that consumes the text by suffixes turns a token into an ast.Span with
// span. col 0 means the position is unknown (an item built without one);
// span then gives the zero Span.
type textAt struct {
	line, col, n int
}
