//ff:type feature=tangdown type=model
//ff:what funcsEntry — one statically read Funcs entry: Fn kind and Usage in/out names
package gen

// funcsEntry is one entry of a package's Funcs registry as read from source.
// In and Out are the Usage `in:`/`out:` names in source order; UsageKnown is
// false when the Usage could not be read (not a string literal or outside the
// supported YAML subset), in which case the call's names are not checked.
type funcsEntry struct {
	Kind       funcKind
	In         []string
	Out        []string
	UsageKnown bool
}
