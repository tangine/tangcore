//ff:type feature=tangdown type=codegen
//ff:what genFlags — which optional imports/shared helpers the generated file needs
package gen

// genFlags gates which optional imports and shared helper functions the
// generated file needs, based on a single scan of the source Document, so the
// generated file never contains an unused function or import.
type genFlags struct {
	Systems          bool
	NeedsTangdown       bool
	NeedsTime        bool
	NeedsCaseHelper  bool
	NeedsCaseTrace   bool
	NeedsCaseOptions bool
	DynamicOptions   bool
}
