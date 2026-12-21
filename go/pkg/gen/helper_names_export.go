//ff:func feature=tangdown type=codegen control=sequence
//ff:what HelperNames — every package-level helper identifier gen may emit into a generated file
package gen

// HelperNames lists every shared package-level helper function gen may
// write into a generated file (writeCaseHelper). Exported for validate, which
// reserves them so no tangdown name can generate a colliding identifier.
func HelperNames() []string {
	return []string{"tangdownCaseVerdict", "tangdownTickOption"}
}
