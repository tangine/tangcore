//ff:func feature=tangdown type=codegen control=sequence
//ff:what helperImports — the imports of the shared tangdown* helpers writeSharedHelpers writes for f
package gen

// helperImports returns the imports the shared helpers writeSharedHelpers
// writes for f use: tangine (tangdownCaseVerdict) — none when f writes no helper.
func helperImports(f genFlags) []importSpec {
	if !f.NeedsCaseHelper {
		return nil
	}
	specs := []importSpec{{Alias: "tangine", Path: "github.com/tangine/tangine/go/pkg/tangine"}}
	if f.DynamicOptions {
		specs = append(specs, importSpec{Alias: "tangdownFmt", Path: "fmt"})
	}
	return specs
}
