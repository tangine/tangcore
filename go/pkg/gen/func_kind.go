//ff:type feature=tangdown type=model
//ff:what funcKind — what a Funcs entry's Fn is, read from its Go signature (unknown/rule/do/invalid)
package gen

// funcKind classifies a Funcs entry's Fn from its declared Go signature.
// funcKindUnknown means the signature could not be read statically (Fn is not
// a top-level function of the package), so the kind is not checked.
type funcKind int

const (
	funcKindUnknown funcKind = iota
	funcKindRule
	funcKindDo
	funcKindInvalid
)
