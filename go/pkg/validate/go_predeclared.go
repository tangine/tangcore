//ff:func feature=tangdown type=util control=sequence
//ff:what goPredeclared — every Go predeclared identifier (types, constants, zero value, builtin functions)
package validate

// goPredeclared returns every identifier the Go spec predeclares in the
// universe block: the types, the constants true/false/iota, the zero value
// nil and the builtin functions.
func goPredeclared() []string {
	return []string{
		"any", "bool", "byte", "comparable", "complex64", "complex128", "error",
		"float32", "float64", "int", "int8", "int16", "int32", "int64", "rune",
		"string", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
		"true", "false", "iota", "nil",
		"append", "cap", "clear", "close", "complex", "copy", "delete", "imag",
		"len", "make", "max", "min", "new", "panic", "print", "println", "real", "recover",
	}
}
