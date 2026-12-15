//ff:func feature=tango type=parser control=sequence
//ff:what TestFileDefItemKoPathMiss — a file definition with two quoted paths is a definition-value error
package ko

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// TestFileDefItemKoPathMiss gives a line the file pattern does not match but
// filePathMissKo recognizes (two strings where one path belongs).
func TestFileDefItemKoPathMiss(t *testing.T) {
	in := "`x` 는 `l` 을 \"a.json\" \"b.json\" 파일에서 읽는다"
	toks, _ := tokenizeKo(in)
	if _, err := fileDefItemKo(scan.Item{Text: in, No: 1}, toks, nil, "t.md"); codeOfKo(err) != diag.CodeDefinitionValue {
		t.Errorf("err = %v, want %s", err, diag.CodeDefinitionValue)
	}
}
