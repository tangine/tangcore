//ff:type feature=tangdown type=parser
//ff:what item — one parsed markdown list item within a tangdown: section
package parser

// item is one markdown list entry (`- ` or `N. `) within a tangdown: section,
// with its nested children (by indentation) already attached.
type item struct {
	Text     string
	Ordered  bool
	Number   int
	Line     int
	Col      int // 1-based byte column of Text in its raw line; 0 = unknown
	Struck   bool
	Children []item
}
