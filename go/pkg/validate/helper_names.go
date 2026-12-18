//ff:func feature=tango type=util control=sequence
//ff:what helperNames — gen's shared package-level helper identifiers (mirror of gen.HelperNames)
package validate

// helperNames mirrors gen.HelperNames: every shared tango* helper function
// gen may write into a generated file.
func helperNames() []string {
	return []string{"tangoCaseVerdict", "tangoTickOption"}
}
