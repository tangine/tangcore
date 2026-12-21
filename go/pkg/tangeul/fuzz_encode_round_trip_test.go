//ff:func feature=tangdown type=util control=sequence
//ff:what FuzzEncodeRoundTrip — en and ko sources that encode and validate keep their AST through .geul
package tangeul

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/codec/en"
	"github.com/tangine/tangcore/go/pkg/codec/ko"
)

// FuzzEncodeRoundTrip runs every input through both codecs (fuzzRoundTrip):
// when a codec encodes it into a valid AST, WriteDoc→ReadDoc must succeed and
// return the same AST up to Line (or, for provides do statements, fail with the
// explicit cannot-be-encoded error). Seeds are the repository's sample sources
// plus a chain and a blank-split case in each locale and an en provides body with
// do statements.
func FuzzEncodeRoundTrip(f *testing.F) {
	fuzzSeedFiles(f, "../parser/testdata/*.md")
	fuzzSeedFiles(f, "../../test/*.md")
	f.Add([]byte("## tangdown:Subject\n- this document is `x` of `p`\n\n## tangdown:See\n- see `s` from `a/s`\n\n## tangdown:Cases\n- in case of `c`\n  1. `a` is a general rule using `s`.`a`\n\n  2. `b` is a general rule using `s`.`b`\n  3. `d` is a general rule using `s`.`d`\n  4. supersede in order: `a` > `b` > `d`\n"))
	f.Add([]byte("## tangdown:주제\n- 이 문서는 `p` 의 `x` 이다\n\n## tangdown:참조\n- `s` 는 `a/s` 에서 참조한다\n\n## tangdown:사안\n- `c` 의 경우에\n  1. `a` 는 `s`.`a` 쓰는 일반 규칙이다\n\n  2. `b` 는 `s`.`b` 쓰는 일반 규칙이다\n  3. `d` 는 `s`.`d` 쓰는 일반 규칙이다\n  4. `a` > `b` > `d` 순서로 배제한다\n"))
	f.Add([]byte("## tangdown:Subject\n- this document is `x` of `p`\n\n## tangdown:See\n- see `s` from `a/s`\n\n## tangdown:Cases\n- in case of `c`\n  1. `a` is a general rule using `s`.`a`\n\n## tangdown:Provides\n- provides `p`\n  1. do `s`.`h` when `c`\n  2. do `s`.`k` unless `c`\n"))
	f.Fuzz(func(t *testing.T, src []byte) {
		fuzzRoundTrip(t, en.ENCodec{}, src)
		fuzzRoundTrip(t, ko.KoCodec{}, src)
	})
}
