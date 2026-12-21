//ff:func feature=tangdown type=codegen control=sequence
//ff:what LookupDefinitionLoader — genListRegistry resolves any loader type to genListLoader
package gen

import "github.com/tangine/tangcore/go/pkg/materialize"

func (genListRegistry) LookupDefinitionLoader(string) (materialize.DefinitionLoader, bool) {
	return genListLoader{}, true
}
