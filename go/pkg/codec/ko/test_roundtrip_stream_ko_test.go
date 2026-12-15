//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestRoundtripStreamKo — mode-1 byte identity through a full .geul serialization (Save then Load); 업무 do fixtures fail Save
package ko

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/tangeul"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// TestRoundtripStreamKo pins mode-1 byte identity across a full .geul
// serialization for the KO codec (plans/tango-ko §7 / TANGEUL §9): each KO fixture
// is encoded, the Doc is saved to a .geul file, loaded back, and RenderVerbatim
// of the loaded Doc must equal the original source byte-for-byte. americano-ko is
// excluded because it does a `한다` on the undeclared alias `기록`, which the
// stream Writer rejects at Save (the same reason the EN suite excludes americano);
// it stays an in-memory-only fixture covered by TestFixtureParity. access-ko and
// transfer-ko carry 업무-body do statements, which GEUL TOULMIN has no slot for:
// their Save must fail with the explicit stream error instead, and so must
// nocases-ko (no 사안 section, an 업무 do). nocases_required-ko, also without a
// 사안 section, holds only required inputs and round-trips byte-identically.
func TestRoundtripStreamKo(t *testing.T) {
	for name, ep := range map[string]string{"access": "접근", "transfer": "이체", "nocases": "ping"} {
		p := filepath.Join("testdata", name+"-ko.md")
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		d, err := KoCodec{}.Encode(src, p)
		if err != nil {
			t.Fatalf("%s: Encode: %v", name, err)
		}
		want := "tangeul/stream: provides \"" + ep + "\": a do statement cannot be encoded"
		if err := tangeul.Save(d, filepath.Join(t.TempDir(), "x.geul")); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: Save err = %v, want %q", name, err, want)
		}
	}
	for _, name := range []string{"rules", "nocases_required"} {
		p := filepath.Join("testdata", name+"-ko.md")
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		d, err := KoCodec{}.Encode(src, p)
		if err != nil {
			t.Errorf("%s: Encode: %v", name, err)
			continue
		}
		out := filepath.Join(t.TempDir(), "roundtrip.geul")
		if err := tangeul.Save(d, out); err != nil {
			t.Errorf("%s: Save: %v", name, err)
			continue
		}
		loaded, err := tangeul.Load(out)
		if err != nil {
			t.Errorf("%s: Load: %v", name, err)
			continue
		}
		if !bytes.Equal(doc.RenderVerbatim(loaded), src) {
			t.Errorf("%s: RenderVerbatim after stream round-trip is not byte-identical to source", name)
		}
	}
}
