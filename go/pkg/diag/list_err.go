//ff:func feature=tangdown type=util control=sequence
//ff:what List.Err — the list as an error, nil when it is empty
package diag

// Err returns l as an error, or nil when l is empty — never a non-nil error
// holding an empty List.
func (l List) Err() error {
	if len(l) == 0 {
		return nil
	}
	return l
}
