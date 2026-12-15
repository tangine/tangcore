//ff:func feature=tango type=util control=sequence
//ff:what FuzzLoad — arbitrary .geul bytes through ReadDoc, the tiling gate, Validate/Lint and WriteDoc never panic
package tangeul

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/stream"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

// FuzzLoad feeds bytes through the Load path (stream.ReadDoc then
// doc.VerifyTiling) and, when they load, through what `tango check md` runs next
// (validate.Validate, validate.Lint) and a re-save (stream.WriteDoc). Any
// error is fine; a panic is a failure. Seeds are the golden .geul files and
// the damaged streams in testdata/corrupt (former panics), so a plain
// `go test` runs only the seeds.
func FuzzLoad(f *testing.F) {
	fuzzSeedFiles(f, "testdata/*.geul")
	fuzzSeedFiles(f, "testdata/corrupt/*.geul")
	f.Fuzz(func(t *testing.T, b []byte) {
		d, err := stream.ReadDoc(b)
		if err != nil {
			return
		}
		if err := doc.VerifyTiling(d); err != nil {
			return
		}
		_ = validate.Validate(d.AST)
		_ = validate.Lint(d.AST)
		_, _ = stream.WriteDoc(d)
	})
}
