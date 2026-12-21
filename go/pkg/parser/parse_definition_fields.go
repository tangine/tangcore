//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what parseDefinitionFields — parse a Definitions struct's "has `f` as Type" child fields
package parser

import "github.com/tangine/tangcore/go/pkg/ast"

// parseDefinitionFields parses each StructDef child field in order,
// collecting the error of every bad field.
func parseDefinitionFields(children []item, path string) ([]ast.Field, error) {
	fields := make([]ast.Field, 0, len(children))
	var errs []error
	for _, child := range children {
		f, err := parseFieldItem(child, path)
		err = trailOrMiss(child, err, func(c item) error {
			_, err := parseFieldItem(c, path)
			return err
		}, "has")
		if err != nil {
			errs = appendError(errs, err)
			continue
		}
		fields = append(fields, f)
	}
	return fields, joinErrors(errs)
}
