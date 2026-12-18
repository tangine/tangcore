//ff:func feature=tango type=codegen control=sequence
//ff:what writeSharedHelpers — writes the flag-gated tangoCaseVerdict helper
package gen

import "strings"

// writeSharedHelpers writes every shared package-level tango* helper f asks
// for: tangoCaseVerdict (writeCaseHelper) when f.NeedsCaseHelper. A
// one-document package writes it into its file; a package of several
// documents writes it once, into its helper file (renderHelperFile).
func writeSharedHelpers(w *strings.Builder, f genFlags) {
	if f.NeedsCaseHelper {
		writeCaseHelper(w, f.NeedsCaseTrace, f.NeedsCaseOptions, f.DynamicOptions, f.Systems)
	}
}
