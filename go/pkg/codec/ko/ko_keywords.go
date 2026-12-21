//ff:type feature=tangdown type=model
//ff:what koKeywords — the KO keyword words (TANGEUL.ko.md §한국어 키워드 목록) that open a statement's clause
package ko

// koKeywords is the KO keyword word set of TANGEUL.ko.md (§한국어 키워드
// 목록), each as the tokenizer leaves it. Text left after a complete statement
// that starts with one of them, or with an ignored particle (koParticles),
// opens a clause of the statement that is broken (TGP-014), not text left
// over (TGP-015) — trailOrMissKo, the counterpart of the EN parser's
// enKeywords.
var koKeywords = map[string]bool{
	"문서는": true, "이다": true, "참조한다": true, "뜻한다": true, "파일에서": true, "읽는다": true,
	"가진다": true, "다음": true, "다음을": true, "타입": true, "경우에": true, "경우를": true, "정하라": true, "필수다": true, "한다면": true,
	"일반": true, "반박": true, "예외": true, "규칙이다": true, "쓰는": true, "판정": true,
	"기준으로": true, "근거로": true, "하는": true, "가중치": true, "보고하는": true,
	"실패를": true, "검토를": true, "무효다": true, "세기로": true, "지지한다": true, "공격한다": true, "배제한다": true,
	"순서로": true, "한다": true, "해서": true, "쓴다": true, "에쓴다": true, "한": true, "번만": true,
	"한번만": true, "아니면": true, "확신": true, "이상이면": true, "초과면": true, "미만이면": true,
	"이하면": true, "발생": true, "시": true, "매": true, "까지": true, "그리고": true,
	"진행한다": true, "판정한다": true, "되돌린다": true,
}
