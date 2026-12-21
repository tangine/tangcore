//ff:type feature=tangdown type=model
//ff:what DoArg — one named argument of a do edge (name → ctx reference or literal)
package ast

// DoArg is one named argument of a do edge, written `name: value` inside the
// argument braces (KO `{list: 맥락["list"], key: "money"} 로`). Value holds the
// ctx key for a CtxArg, the decoded string for a StringArg, the JSON number
// text for a NumberArg, "true"/"false" for a BoolArg and "" for a NullArg. A CtxArg may go one level deeper: Sub is the
// second-level key (KO 맥락["user"]["id"], EN ctx["user"]["id"]); "" means a
// top-level reference. An ObjectArg/ArrayArg is a json-like value whose
// entries are Items (object fields carry Name, array elements have Name "").
// The same type carries a rule's `{…}` arguments (Node.Args, InlineRule.Args).
// Arguments are named, so their order carries no meaning; Args keep source
// order only so rendering is stable.
type DoArg struct {
	Name      string    `json:"name"`
	Kind      DoArgKind `json:"kind"`
	Value     string    `json:"value"`
	Sub       string    `json:"sub,omitempty"`
	Field     string    `json:"field,omitempty"`    // optional verdict or results selector on judgments
	Items     []DoArg   `json:"items,omitempty"`    // ObjectArg fields / ArrayArg elements
	NameSpan  Span      `json:"nameSpan,omitzero"`  // the argument name (key)
	ValueSpan Span      `json:"valueSpan,omitzero"` // the value as written
}
