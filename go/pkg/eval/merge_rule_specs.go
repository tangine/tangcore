//ff:func feature=tangdown type=engine control=iteration dimension=1
//ff:what mergeRuleSpecs — merge rule-owned Backing with caller-supplied Backing, rejecting same-name conflicts
package eval

import (
	"fmt"
	"reflect"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// mergeRuleSpecs returns owned followed by every supplied Spec whose name is not
// already present. A supplied Spec sharing a name with an existing one must be
// deeply equal to it; otherwise the merge fails.
func mergeRuleSpecs(owned, supplied tangine.Backing) (tangine.Backing, error) {
	merged := append(tangine.Backing(nil), owned...)
	for _, candidate := range supplied {
		existing := merged.Find(candidate.SpecName())
		if existing == nil {
			merged = append(merged, candidate)
			continue
		}
		if !reflect.DeepEqual(existing, candidate) {
			return nil, fmt.Errorf("conflicting Spec %q supplied to rule", candidate.SpecName())
		}
	}
	return merged, nil
}
