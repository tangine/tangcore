//ff:func feature=tango type=validator control=sequence
//ff:what TestDefinitionNotSpec — the general rule of termSpecGraph always claims a violation; only its exceptions lift it
package validate

import (
	"testing"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TestDefinitionNotSpec(t *testing.T) {
	if got, ev := definitionNotSpec(toulmin.NewContext(), nil); got != 1 || ev != nil {
		t.Fatalf("definitionNotSpec = %v, %v; want 1, nil", got, ev)
	}
}
