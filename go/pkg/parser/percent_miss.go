//ff:func feature=tangdown type=parser control=selection
//ff:what percentMiss — the error for a certainty clause without an unsigned integer percent
package parser

import "github.com/tangine/tangcore/go/pkg/diag"

// percentMiss reports a certainty clause whose operator is not followed by
// digits: a signed number (-5%) is a percent out of 0..100 (TGP-016, as KO);
// anything else is a missing percent (TGP-014).
func percentMiss(rest, path string, line int) error {
	switch {
	case len(rest) > 1 && (rest[0] == '-' || rest[0] == '+') && rest[1] >= '0' && rest[1] <= '9':
		return errAt(path, line, diag.CodeNumber, "certainty percent must be an integer 0..100, got %q", rest)
	default:
		return errAt(path, line, diag.CodeSyntax, "expected an integer percent after the certainty operator, got %q", rest)
	}
}
