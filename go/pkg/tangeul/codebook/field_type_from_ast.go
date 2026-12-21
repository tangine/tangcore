//ff:func feature=tangdown type=util control=selection
//ff:what FieldTypeFromAST — map an ast.Field.Type string to its FieldTypeCode
package codebook

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// FieldTypeFromAST maps a canonical ast.Field.Type string (one of the ten
// TANGEUL basic type names) to its FieldTypeCode. An unrecognized string is a
// hard error — never a silent fallback.
func FieldTypeFromAST(name string) (tangine.FieldTypeCode, error) {
	switch name {
	case "Text":
		return tangine.FieldText, nil
	case "Integer":
		return tangine.FieldInteger, nil
	case "Number":
		return tangine.FieldNumber, nil
	case "Boolean":
		return tangine.FieldBoolean, nil
	case "Email":
		return tangine.FieldEmail, nil
	case "Date":
		return tangine.FieldDate, nil
	case "Time":
		return tangine.FieldTime, nil
	case "URL":
		return tangine.FieldURL, nil
	case "Currency":
		return tangine.FieldCurrency, nil
	case "Quantity":
		return tangine.FieldQuantity, nil
	default:
		return 0, fmt.Errorf("tangeul/codebook: unknown field type %q", name)
	}
}
