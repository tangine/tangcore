//ff:func feature=tango type=validator control=selection
//ff:what definitionFieldsInvalid — whether a definition populates fields that its Kind does not allow
package validate

import (
	"github.com/toulminhq/tangocore/go/internal/check"
	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// definitionFieldsInvalid reports whether d carries fields foreign to its Kind:
// a const has no fields/strings/loader; a struct has no value/spec/strings/loader;
// a string list has no value/spec/fields/loader; a file definition has no
// value/spec/fields/strings but needs both a loader type and a file path. An
// unknown Kind is always invalid.
func definitionFieldsInvalid(d ast.Definition) bool {
	return violates(check.CheckingInvaliddefinition, map[string]any{
		"constant": d.Kind == ast.ConstDef, "structure": d.Kind == ast.StructDef, "list": d.Kind == ast.StringListDef, "fileSpec": d.Kind == ast.FileSpecDef,
		"recognized": d.Kind == ast.ConstDef || d.Kind == ast.StructDef || d.Kind == ast.StringListDef || d.Kind == ast.FileSpecDef,
		"fields":     len(d.Fields) != 0, "strings": len(d.Strings) != 0, "reference": d.SpecRef != nil,
		"load": d.LoadType != "", "filePath": d.FilePath != "", "value": d.Value != "",
	})
}
