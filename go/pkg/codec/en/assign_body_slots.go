//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what assignBodySlots — assign run/check StmtRefs to a body's items by per-kind counters
package en

import (
	"fmt"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/codec/scan"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// assignBodySlots walks an endpoint/internal body in source order, classifying each
// item by parseRunCheck (slotKind 1 Run, 2 Check) and assigning the next per-kind
// counter as slotIdx. The backtick name is checked against the AST slice value; a
// mismatch, overflow, or malformed line is a scanner/parser drift reported as error.
func assignBodySlots(children []scan.Item, code tangine.SectionCode, idx int, runs, checks []string, refByLine map[int]doc.StmtRef) error {
	runN, checkN := 0, 0
	for _, ch := range children {
		if ch.Struck {
			continue
		}
		slotKind, name, isBody, err := parseRunCheck(ch.Text)
		if err != nil {
			return fmt.Errorf("tangdown/codec/en: line %d: %w", ch.No, err)
		}
		if !isBody {
			continue
		}
		slice, slotIdx := checks, checkN
		if slotKind == 1 {
			slice, slotIdx = runs, runN
		}
		if err := verifyName(slice, slotIdx, name); err != nil {
			return fmt.Errorf("tangdown/codec/en: line %d: %w", ch.No, err)
		}
		refByLine[ch.No] = doc.StmtRef{Sec: code, Path: []int{idx, slotKind, slotIdx}}
		runN, checkN = bumpCounter(slotKind, runN, checkN)
	}
	return nil
}
