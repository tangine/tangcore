//ff:func feature=tango type=validator control=sequence
//ff:what definitionNotSpec — rule: a definition used as a with term does not produce a Spec by default
package validate

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

// definitionNotSpec is the general rule of termSpecGraph: a definition named
// as a with term is a plain value — no Spec — unless an exception holds.
func definitionNotSpec(_ toulmin.Context, _ toulmin.Backing) (float64, any) {
	return 1, nil
}
