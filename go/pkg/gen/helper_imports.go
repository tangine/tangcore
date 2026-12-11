//ff:func feature=tango type=codegen control=sequence
//ff:what helperImports — the imports of the shared tango* helpers writeSharedHelpers writes for f
package gen

// helperImports returns the imports the shared helpers writeSharedHelpers
// writes for f use: toulmin (tangoCaseVerdict) — none when f writes no helper.
func helperImports(f genFlags) []importSpec {
	if !f.NeedsCaseHelper {
		return nil
	}
	return []importSpec{{Alias: "toulmin", Path: "github.com/toulminhq/toulmin/go/pkg/toulmin"}}
}
