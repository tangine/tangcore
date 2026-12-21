//ff:func feature=tangdown type=util control=sequence
//ff:what joinArgPath — the entry path of an object field under its container's path (`claims.id`)
package validate

// joinArgPath returns the entry path of the field name inside the container
// written at path at: the bare name at the top level, `at.name` below it.
func joinArgPath(at, name string) string {
	if at == "" {
		return name
	}
	return at + "." + name
}
