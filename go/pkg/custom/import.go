//ff:type feature=custom type=model
//ff:what Import — import 하나(경로·별칭·위치). 기록하고, I/O 패키지 금지(TSV-011)만 파일에서 따로 검사한다
package custom

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Import is one import spec. Path is the import path without quotes;
// Name is the alias as written ("", ".", "_" or a name). Imports are
// recorded; the only paths refused are the I/O packages (TSV-011,
// checked on the file, not on this model), and whether a path inside
// the project uses the manifest backend.module is a cross check.
type Import struct {
	Name string
	Path string
	Pos  diagnostic.Pos
}
