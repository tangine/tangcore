//ff:func feature=tangdown type=codegen control=sequence
//ff:what LoadDefinition — genListLoader always yields the snapshot ["loaded"]
package gen

import "github.com/tangine/tangcore/go/pkg/materialize"

func (genListLoader) LoadDefinition(materialize.DefinitionLoadRequest) (materialize.DefinitionSnapshot, error) {
	return materialize.DefinitionSnapshot{Strings: []string{"loaded"}}, nil
}
