//ff:type feature=tangdown type=parser
//ff:what ENCodec — the English surface codec (doc.Codec) over the shared parser and scanner
package en

// ENCodec is the English (`en`) surface codec. It encodes English TANGEUL v0.3
// markdown into a doc.Doc by reusing parser for the AST and the shared
// codec/scan for a byte-faithful Block tiling (README contract §3). It fully
// satisfies doc.Codec: Locale and Encode, and the mode-2 RenderStmt
// regeneration (render_stmt.go).
type ENCodec struct{}
