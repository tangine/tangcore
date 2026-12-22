//ff:type feature=tangdown type=model
//ff:what Exec — an execution statement (do in a provides body; do/undo/run in a legacy case)
package ast

// Exec is a single execution statement. In a tangdown:Provides endpoint body or a
// tangdown:Internal trigger body it is a do statement whose Node is the condition
// case name: the do fires when that case is established, or — when Unless is
// set (KO `이 아니면`, EN `unless`) — when it is not. An empty Node is an
// unconditional do that always fires. NodeAlias, when set, qualifies Node
// with the See alias of another TANGDOWN package (`alias`.`case`). Cases only
// judge, so an Exec inside a Case (do, undo, run attached to a node) is no
// longer valid; the field remains so older ASTs and streams can still be read
// and rejected.
//
// A do statement may carry named arguments (Args: a ctx reference, a literal,
// or a json-like object/array of them) and outputs (Outputs: each a function
// output name written to a ctx path). Args and Outputs keep source order for
// rendering; as named entries their order has no meaning.
type Exec struct {
	Each        []Iteration `json:"each,omitempty"`
	SystemAlias string      `json:"systemAlias,omitempty"`
	System      string      `json:"system,omitempty"`
	Kind        ExecKind    `json:"kind"`
	Func        *Ref        `json:"func,omitempty"`       // do/undo target
	Args        []DoArg     `json:"args,omitempty"`       // do named arguments, in source order
	Outputs     []DoOutput  `json:"outputs,omitempty"`    // do outputs, in source order
	Case        string      `json:"case,omitempty"`       // run target case
	Node        string      `json:"node"`                 // when <node> trigger (a case name in a provides/internal body; "" = unconditional do)
	NodeAlias   string      `json:"node_alias,omitempty"` // See alias of a condition case in another TANGDOWN package (`alias`.`case`); "" = same package
	Unless      bool        `json:"unless,omitempty"`     // negated condition: fires when Node is not established
	Once        bool        `json:"once,omitempty"`
	Certainty   *Certainty  `json:"certainty,omitempty"`
	Line        int         `json:"line"`
	Col         int         `json:"col,omitempty"`     // byte column of the statement start (1-based; 0 = unknown)
	EndLine     int         `json:"endLine,omitempty"` // line where the statement ends
	EndCol      int         `json:"endCol,omitempty"`  // byte column just past the statement end (exclusive)
	CondSpan    Span        `json:"condSpan,omitzero"` // the condition case reference (`case` or `alias`.`case`)
}
