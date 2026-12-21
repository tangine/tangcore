//ff:func feature=tangdown type=util control=selection
//ff:what FieldTypeToAST — map a FieldTypeCode back to its ast.Field.Type string
package codebook

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"
)

// FieldTypeToAST maps a FieldTypeCode back to its canonical ast.Field.Type
// string, the inverse of FieldTypeFromAST. An unrecognized code is a hard error
// — never a silent fallback.
func FieldTypeToAST(c tangine.FieldTypeCode) (string, error) {
	switch c {
	case tangine.FieldText:
		return "Text", nil
	case tangine.FieldInteger:
		return "Integer", nil
	case tangine.FieldNumber:
		return "Number", nil
	case tangine.FieldBoolean:
		return "Boolean", nil
	case tangine.FieldEmail:
		return "Email", nil
	case tangine.FieldDate:
		return "Date", nil
	case tangine.FieldTime:
		return "Time", nil
	case tangine.FieldURL:
		return "URL", nil
	case tangine.FieldCurrency:
		return "Currency", nil
	case tangine.FieldQuantity:
		return "Quantity", nil
	default:
		return "", fmt.Errorf("tangeul/codebook: unknown tangine.FieldTypeCode 0x%04X", uint16(c))
	}
}
