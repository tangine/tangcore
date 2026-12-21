//ff:func feature=check type=test control=sequence
//ff:what TestAstCmdTransferHasSubjectField — ast on the transfer .geul fixture prints JSON with a subject field
package check

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
)

// TestAstCmdTransferHasSubjectField saves the transfer fixture to a .geul file,
// runs "tangdown ast" against it, and checks that the printed JSON decodes with
// subject == "transfer".
func TestAstCmdTransferHasSubjectField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "transfer.geul")
	saveTangeul(t, path, buildTransferDoc())

	var out bytes.Buffer
	var cliErr bytes.Buffer
	if code := runCLI(t, []string{"ast", path}, &out, &cliErr); code != 0 {
		t.Fatalf("exit %d: %s", code, cliErr.String())
	}
	var decoded struct {
		Subject string `json:"subject"`
	}
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("json.Unmarshal: %v (output: %s)", err, out.String())
	}
	if decoded.Subject != "transfer" {
		t.Errorf("subject = %q, want %q", decoded.Subject, "transfer")
	}
}
