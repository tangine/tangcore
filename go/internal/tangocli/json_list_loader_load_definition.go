//ff:func feature=cli type=model control=sequence
//ff:what jsonListLoader.LoadDefinition — read the resolved file as one JSON array of strings
package tangocli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/toulminhq/tangocore/go/pkg/materialize"
)

// LoadDefinition reads req.ResolvedPath and decodes it as exactly one JSON
// array of strings (order and duplicates kept; `[]` is valid). A read failure,
// malformed JSON, non-string elements, trailing data, or `null` is an error.
func (jsonListLoader) LoadDefinition(req materialize.DefinitionLoadRequest) (materialize.DefinitionSnapshot, error) {
	data, err := os.ReadFile(req.ResolvedPath)
	if err != nil {
		return materialize.DefinitionSnapshot{}, err
	}
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return materialize.DefinitionSnapshot{}, fmt.Errorf("want a JSON array of strings: %w", err)
	}
	if list == nil {
		return materialize.DefinitionSnapshot{}, fmt.Errorf("want a JSON array of strings, got null")
	}
	return materialize.DefinitionSnapshot{Strings: list}, nil
}
