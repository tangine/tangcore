//ff:type feature=tangdown type=model
//ff:what DoArgKind — what a do argument's value is (ctx reference, string, number, bool, null, object, array)
package ast

// DoArgKind classifies the value of a DoArg.
type DoArgKind string

const (
	// CtxArg reads the value from ctx at run time (KO 맥락["key"], EN ctx["key"]).
	CtxArg DoArgKind = "ctx"
	// StringArg is a constant string literal ("money").
	StringArg DoArgKind = "string"
	// NumberArg is a constant JSON number written bare (-1, 0.5, -1.5e3); Value
	// holds the text as written. An integer (no '.', 'e' or 'E') becomes int64,
	// anything else float64.
	NumberArg DoArgKind = "number"
	// BoolArg is the constant true or false (Value "true"/"false").
	BoolArg DoArgKind = "bool"
	// NullArg is the constant null (nil in Go; Value "").
	NullArg DoArgKind = "null"
	// ObjectArg is a json-like object {name: value, …}; its fields are DoArg.Items.
	ObjectArg DoArgKind = "object"
	// ArrayArg is a json-like array [value, …]; its elements are DoArg.Items (Name "").
	ArrayArg DoArgKind = "array"
)
