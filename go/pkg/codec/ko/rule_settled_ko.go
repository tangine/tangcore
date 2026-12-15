//ff:func feature=tango type=parser control=sequence
//ff:what ruleSettledKo — parse one 규칙 entry, its statement error settled by trailOrMissKo
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
)

// ruleSettledKo parses the 규칙 entry it (ruleItemKo); a statement error is
// settled as text left over, a broken rule or no rule (trailOrMissKo, the
// rule form ending in 규칙이다 or, removed, 이다).
func ruleSettledKo(it scan.Item, path string) (ast.InlineRule, error) {
	rule, err := ruleItemKo(it, path)
	return rule, trailOrMissKo(it, err, func(c scan.Item) error {
		_, err := ruleItemKo(c, path)
		return err
	}, "규칙이다", "이다")
}
