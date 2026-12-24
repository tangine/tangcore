//ff:type feature=custom type=model
//ff:what Func — var Funcs(tangine.Registry) 항목 하나(키 이름·종류·Usage in/out 이름·Usage 읽힘·키 위치)
package custom

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Func is one entry of the package's var Funcs = tangine.Registry{...},
// the functions TANGDOWN may call (tangine R2). Name is the key (the Go
// function name). Kind is KindRule or KindDo when Fn is an exported rule
// or do function of this package, "" otherwise (TSV-008) or when the
// entry value could not be read (TSV-007). In and Out are the names of
// the Usage in: and out: parameters in source order; UsageKnown is true
// when the Usage was read with tangine.ParseUsage and is valid for the
// kind (otherwise TSV-009 or TSV-007, and In and Out are nil). Pos is the
// key string literal inside Funcs.
type Func struct {
	Name       string
	Kind       Kind
	In         []string
	Out        []string
	UsageKnown bool
	Pos        diagnostic.Pos
}
