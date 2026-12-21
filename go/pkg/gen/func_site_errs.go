//ff:func feature=tangdown type=validator control=sequence pattern=error-collection
//ff:what funcSiteErrs — checks one call site against its package's Funcs: listed, kind, usage names
package gen

import "github.com/tangine/tangcore/go/pkg/diag"

// funcSiteErrs checks one call site against t (none when t has a Problem —
// CheckFuncs reports that once, TGV-040): the
// package must declare Funcs, the name must be listed, its kind (when
// readable) must be the one the site needs, and (when the Usage is readable)
// the site's argument and output names must be Usage names. Each violation
// is an error-severity diagnostic: TGV-033 (no Funcs), TGV-034 (not
// listed), TGV-035 (kind), and usageNameErrs' TGV-036/037.
func funcSiteErrs(path string, site funcSite, t *funcsTable) diag.List {
	if t.Problem != "" {
		return nil
	}
	where := site.Label + " `" + site.Ref.Alias + "`.`" + site.Ref.Name + "`"
	if !t.Declared {
		return diag.List{locatedErr(diag.CodeFuncsMissing, path, site.Ref.Span, site.At, "%s: package %q has no Funcs; TANGDOWN can call only functions listed in Funcs", where, t.ImportPath)}
	}
	e, ok := t.Entries[site.Ref.Name]
	if !ok {
		return diag.List{locatedErr(diag.CodeFuncUnlisted, path, site.Ref.Span, site.At, "%s: %q is not listed in Funcs of package %q (listed: %s)", where, site.Ref.Name, t.ImportPath, allowedNames(sortedEntryNames(t.Entries)))}
	}
	var errs diag.List
	if e.Kind != funcKindUnknown && e.Kind != site.Want {
		errs = append(errs, locatedErr(diag.CodeFuncKind, path, site.Ref.Span, site.At, "%s: %q in Funcs of package %q is %s; %s needs %s", where, site.Ref.Name, t.ImportPath, kindPhrase(e.Kind), site.Role, kindPhrase(site.Want)))
	}
	if e.UsageKnown {
		errs = append(errs, usageNameErrs(path, where, site, e)...)
	}
	return errs
}
