//ff:type feature=tangdown type=model
//ff:what DoOutput — a do edge's output: the function output Name written to a ctx key (one or two levels)
package ast

// DoOutput is one entry of a do statement's output block: the function's
// output named Name is written to the ctx key Key (KO
// `해서 {total: 맥락["total"]} 에 쓴다`, EN `into {total: ctx["total"]}`). Sub is
// the optional second-level key (맥락["user"]["token"], ctx["user"]["token"]);
// "" means a top-level key.
type DoOutput struct {
	Key      string `json:"key"`
	Sub      string `json:"sub,omitempty"`
	Name     string `json:"name"`
	NameSpan Span   `json:"nameSpan,omitzero"` // the output name (key)
	KeySpan  Span   `json:"keySpan,omitzero"`  // the ctx reference written to
}
