//ff:type feature=tango type=model
//ff:what caseBodyFinalsKo, bodyFinalsKo — the sentence-final keywords of the 사안 body forms and of the 업무/내부 body forms
package ko

// caseBodyFinalsKo are the sentence-final keywords of the 사안 body forms —
// node (규칙이다), require (필수다), attack (무효다, 공격한다), supersede
// (배제한다) and the execution forms a case rejects (execFinalKo).
// bodyFinalsKo are those of an 업무 or 내부 body: require and the execution
// forms. An item without one of them is no statement of its body (TGP-013,
// trailOrMissKo), the counterpart of the EN parser's caseBodyKeywords and
// bodyKeywords.
var (
	caseBodyFinalsKo = []string{"규칙이다", "필수다", "무효다", "공격한다", "반박한다", "지지한다", "배제한다", "한다", "쓴다", "에쓴다", "진행한다", "판정한다", "되돌린다"}
	bodyFinalsKo     = []string{"필수다", "한다", "쓴다", "에쓴다", "진행한다", "판정한다", "되돌린다"}
)
