//ff:type feature=custom type=model
//ff:what CodeInfo — codes.yaml 항목 하나(코드, 상수 이름, 요약, 레거시 이름, 설명, 예시, 고치는 법, 은퇴, 규칙 메타). yongol pkg/diagnostic.CodeInfo와 같은 꼴
package custom

// CodeInfo is one entry of codes.yaml, the single source of the
// package's diagnostic codes, in the entry shape of yongol
// pkg/diagnostic.CodeInfo (yongol prints it with yongl explain).
//
// Level is not written in the YAML: it comes from the kind letter of Code.
// Name is the Go constant; the default is "Code" + Code without '-'. A
// retired code keeps its number so it is never reused, and gets no
// constant. The rule metadata (invariant … basis) is read and kept as
// written.
type CodeInfo struct {
	Code    string  `yaml:"code"`    // e.g. TSV-011
	Name    string  `yaml:"name"`    // Go constant name
	Level   Level   `yaml:"-"`       // from the kind letter of Code
	Summary string  `yaml:"summary"` // one line: what the code reports; required unless retired
	Legacy  string  `yaml:"legacy"`  // legacy code or rule name(s); "" when new
	Explain string  `yaml:"explain"` // longer explanation; "" when not written
	Example Example `yaml:"example"` // inputs before and after the fix; empty when not written
	Fix     string  `yaml:"fix"`     // how to fix it; "" when not written
	Retired bool    `yaml:"retired"` // number kept, never reused, no constant

	Invariant  string   `yaml:"invariant"`
	Why        string   `yaml:"why"`
	Except     []string `yaml:"except"`
	Supersedes []string `yaml:"supersedes"`
	Basis      string   `yaml:"basis"`
}
