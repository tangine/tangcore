//ff:func feature=tango type=codegen control=sequence
//ff:what GoIdentExported — exported goIdentExported, so validate can predict gen's exported identifiers
package gen

// GoIdentExported is goIdentExported exported for validate: the exact
// exported (PascalCase) Go identifier gen derives from a tango name.
func GoIdentExported(name string) string {
	return goIdentExported(name)
}
