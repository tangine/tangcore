//ff:func feature=custom type=test control=sequence
//ff:what pkgBuilder.ioCalls — os를 부르는 이름(별칭 포함)으로 쓴 파일 함수는 호출이든 값이든 TSV-011, Getenv 같은 다른 os 함수와 다른 패키지의 같은 이름은 진단 없음
package custom

import (
	"slices"
	"testing"
)

func TestPkgBuilderIOCalls(t *testing.T) {
	src := "package p\n\n" +
		"import (\n\t\"os\"\n\txos \"os\"\n\t\"path/filepath\"\n)\n\n" +
		"func a() string { return os.Getenv(\"X\") }\n" + // line 9: allowed
		"func b() { os.Remove(\"x\") }\n" + // line 10
		"func c() { xos.WriteFile(\"x\", nil, 0o644) }\n" + // line 11: alias
		"var read = os.ReadFile\n" + // line 12: as a value
		"func d() { filepath.Rename(\"x\") }\n" + // line 13: not os
		"func e() { _, _ = os.Stat(\"x\"); _ = os.ErrNotExist }\n" // line 14
	b := newBuilder()
	b.ioCalls(mustGoFile(t, "p/a.go", src), []string{"os", "xos"})
	want := []string{
		"p/a.go:10:12 " + CodeIO,
		"p/a.go:11:12 " + CodeIO,
		"p/a.go:12:12 " + CodeIO,
		"p/a.go:14:19 " + CodeIO,
	}
	if got := diagCodes("", b.diags); !slices.Equal(got, want) {
		t.Errorf("diags = %v\nwant %v", got, want)
	}
}
