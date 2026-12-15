//ff:func feature=tango type=parser control=sequence
//ff:what doBlocksKo — read a matched do statement's argument and output blocks
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// doBlocksKo reads the captured {…} blocks of a matched do statement: the
// argument block (parseArgObjectKo — an empty top-level {} is an error) and
// the output block (parseDoOutputBlockKo), with their spans in it. Either
// may be absent.
func doBlocksKo(caps map[string][]tokKo, it scan.Item, path string) ([]ast.DoArg, []ast.DoOutput, error) {
	line := it.No
	var args []ast.DoArg
	var outs []ast.DoOutput
	var err error
	if b := caps["args"]; len(b) > 0 {
		if args, _, err = parseArgObjectKo(b[0].Text, line, it.Col+b[0].End, path); err != nil {
			return nil, nil, err
		}
		if len(args) == 0 {
			return nil, nil, errAtKo(path, line, diag.CodeArgBlock, "empty do argument block {} (omit the block instead)")
		}
	}
	if b := caps["out"]; len(b) > 0 {
		if outs, _, err = parseDoOutputBlockKo(b[0].Text, line, it.Col+b[0].End, path); err != nil {
			return nil, nil, err
		}
	}
	return args, outs, nil
}
