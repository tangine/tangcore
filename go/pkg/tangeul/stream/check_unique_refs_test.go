//ff:func feature=tangdown type=util control=sequence
//ff:what TestCheckUniqueRefs — distinct statement refs pass; a repeated one (prose ignored) fails
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestCheckUniqueRefs accepts distinct StmtRefs alongside prose and rejects two
// Subject statements.
func TestCheckUniqueRefs(t *testing.T) {
	subj := doc.Block{Kind: doc.StmtBlock, Ref: doc.StmtRef{Sec: tangine.SectionSubject}}
	see := doc.Block{Kind: doc.StmtBlock, Ref: doc.StmtRef{Sec: tangine.SectionSee, Path: []int{0}}}
	prose := doc.Block{Kind: doc.ProseBlock}
	if err := checkUniqueRefs(&doc.Doc{Blocks: []doc.Block{prose, subj, prose, see}}); err != nil {
		t.Fatalf("distinct refs: %v", err)
	}
	if err := checkUniqueRefs(&doc.Doc{Blocks: []doc.Block{subj, prose, subj}}); err == nil {
		t.Fatal("repeated Subject ref: want error")
	}
}
