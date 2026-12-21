//ff:func feature=tangdown type=parser control=sequence
//ff:what codeOfKo — test helper returning the TGP code of a KO parser error ("" for nil or another error)
package ko

import "errors"

// codeOfKo returns the diagnostic code carried by err ("" when err is nil or
// not a KO positioned error).
func codeOfKo(err error) string {
	var pe *posErrorKo
	if errors.As(err, &pe) {
		return pe.Code
	}
	return ""
}
