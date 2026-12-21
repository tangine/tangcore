//ff:type feature=custom type=model
//ff:what Level — 진단 수준(check는 오류, lint는 조언)
package custom

// Level is the severity of a diagnostic: check is an error (tangdown check custom
// exits 1, yongol stops generation), lint is advice.
type Level string

// Diagnostic levels.
const (
	LevelCheck Level = "check"
	LevelLint  Level = "lint"
)
