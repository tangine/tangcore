//ff:func feature=tangdown type=codegen control=sequence
//ff:what GoIdent — exported goIdent, so validate can predict gen's unexported identifiers
package gen

// GoIdent is goIdent exported for validate: the exact unexported Go
// identifier gen derives from a tangdown name (camelCase, Hangul romanized,
// other runes dropped, "_" when nothing survives).
func GoIdent(name string) string {
	return goIdent(name)
}
