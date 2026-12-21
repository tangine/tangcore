//ff:func feature=tangdown type=engine control=sequence
//ff:what Validate — derivedSpec is always valid
package eval

func (s *derivedSpec) Validate() error { return nil }
