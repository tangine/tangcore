//ff:func feature=tangdown type=util control=selection
//ff:what namelessKind — whether a namedItem kind is turned into a Go identifier by gen
package validate

// namelessKind reports whether gen derives a Go identifier from names of this
// kind (so a name that romanizes to nothing cannot be generated).
func namelessKind(kind string) bool {
	switch kind {
	case "case name", "node name", "Rules entry", "Definitions term", "field name", "Endpoint name":
		return true
	default:
		return false
	}
}
