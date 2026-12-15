//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what defFieldsKo — parse a struct definition's non-struck field children
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// defFieldsKo parses the non-struck field children of a struct definition
// (fieldItemKo). Struck fields are comments, as in the EN parser, so the
// fields line up with their anchors (definitionFieldAnchorsKo).
func defFieldsKo(items []scan.Item, path string) ([]ast.Field, error) {
	fields := make([]ast.Field, 0, len(items))
	for _, it := range items {
		if it.Struck {
			continue
		}
		f, err := fieldItemKo(it, path)
		err = trailOrMissKo(it, err, func(c scan.Item) error {
			_, err := fieldItemKo(c, path)
			return err
		}, "가진다")
		if err != nil {
			return nil, err
		}
		fields = append(fields, f)
	}
	return fields, nil
}
