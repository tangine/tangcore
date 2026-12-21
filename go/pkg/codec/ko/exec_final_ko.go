//ff:type feature=tangdown type=model
//ff:what execFinalKo — sentence-final keywords of the execution statements and the form each selects
package ko

// execFinalKo maps the sentence-final keyword of an execution statement to
// its form: "do" (한다, 쓴다, and 에쓴다 written flush), "run"/"check"
// (진행한다/판정한다 — removed), or "undo" (되돌린다 — not accepted).
var execFinalKo = map[string]string{
	"한다":   "do",
	"쓴다":   "do",
	"에쓴다":  "do",
	"진행한다": "run",
	"판정한다": "check",
	"되돌린다": "undo",
}
