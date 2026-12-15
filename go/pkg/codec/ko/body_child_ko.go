//ff:func feature=tango type=parser control=sequence
//ff:what bodyChildKo — parse one 업무 body child: a require (필수다) or a do statement
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// bodyChildKo parses one 업무 body child: an item with 필수다 is a require
// (requireItemKo, isReq true), anything else a do statement (bodyItemKo, owner
// naming the endpoint in messages; 진행한다·판정한다·되돌린다 are rejected).
// Only the one that applies is non-zero.
func bodyChildKo(it scan.Item, owner, path string) (req ast.Require, exec ast.Exec, isReq bool, err error) {
	if req, ok, err := requireItemKo(it, path); ok {
		return req, ast.Exec{}, true, err
	}
	exec, err = bodyItemKo(it, owner, path)
	return ast.Require{}, exec, false, err
}
