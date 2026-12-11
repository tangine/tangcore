//ff:func feature=cli type=command control=sequence
//ff:what detectLocale — infer the authoring locale of an unnamed source (diagnostics say `<input>:N:`)
package tangocli

// detectLocale infers the authoring locale of a text surface whose file name is
// not known; it is detectLocaleFile with "<input>" standing in for the path.
func detectLocale(src []byte) (string, error) {
	return detectLocaleFile("<input>", src)
}
