//ff:func feature=tango type=parser control=sequence
//ff:what requireItemKo — parse an 업무 body item as a require statement when it holds 필수다
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// requireItemKo parses an 업무 body item as a require statement
// (matchRequireKo) when it holds the keyword 필수다; ok is false otherwise, so
// the caller reads the item as a do statement.
func requireItemKo(it scan.Item, path string) (ast.Require, bool, error) {
	toks, err := stmtToksKo(it, path)
	if err != nil || !hasWordKo(toks, "필수다") {
		return ast.Require{}, false, nil
	}
	req, err := matchRequireKo(toks, it, path)
	return req, true, err
}
