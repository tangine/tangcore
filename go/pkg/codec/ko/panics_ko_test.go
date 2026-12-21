//ff:func feature=tangdown type=parser control=sequence
//ff:what panicsKo — test helper reporting whether f panics
package ko

// panicsKo reports whether calling f panics.
func panicsKo(f func()) (p bool) {
	defer func() { p = recover() != nil }()
	f()
	return false
}
