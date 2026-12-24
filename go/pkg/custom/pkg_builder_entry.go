//ff:func feature=custom type=rule control=sequence
//ff:what pkgBuilder.entry — 읽은 Funcs 항목 하나를 기록한다: Fn이 이 패키지의 rule·do가 아니면 TSV-008, Usage가 무효면 TSV-009
package custom

import (
	"github.com/tangine/tangcore/go/internal/check"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// entry records the readable Funcs entry name (key at at): its kind
// from Fn (entryKind; TSV-008 when Fn is no rule or do function of the
// package) and its Usage names (usageNames; TSV-009 when the Usage is
// invalid for the kind).
func (b *pkgBuilder) entry(name string, at diagnostic.Pos, raw rawEntry) {
	kind, why := b.entryKind(name, raw.fn)
	if contract(check.CheckingUnreadableentry, map[string]any{"reason": why}) {
		b.diags = append(b.diags, newDiagnostic(at, CodeFuncsEntry, "Funcs entry "+name+" "+why))
	}
	in, out, bad := usageNames(raw.usage, kind)
	if contract(check.CheckingInvalidusage, map[string]any{"problem": bad}) {
		b.diags = append(b.diags, newDiagnostic(at, CodeFuncsUsage, "Funcs entry "+name+" has an invalid Usage: "+bad))
	}
	b.pkg.Funcs = append(b.pkg.Funcs, Func{Name: name, Kind: kind, In: in, Out: out, UsageKnown: bad == "", Pos: at})
}
