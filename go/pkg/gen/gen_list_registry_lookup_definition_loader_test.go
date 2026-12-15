//ff:func feature=tango type=codegen control=sequence
//ff:what LookupDefinitionLoader — genListRegistry resolves any loader type to genListLoader
package gen

import "github.com/toulminhq/tangocore/go/pkg/materialize"

func (genListRegistry) LookupDefinitionLoader(string) (materialize.DefinitionLoader, bool) {
	return genListLoader{}, true
}
