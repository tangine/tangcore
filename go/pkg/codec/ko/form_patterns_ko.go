//ff:type feature=tangdown type=model
//ff:what formPatternsKo — the compiled KO sentence-form patterns, one per statement form
package ko

// modsPatKo is the fixed-order adnominal modifier run shared by case node
// registrations and 규칙 host declarations: 기준 (terms and at most one {…}
// block joined by 그리고), 근거, 가중치, and 보고, each optionally followed by
// the separating comma.
const modsPatKo = "((N:with | B:args) (그리고 (N:with | B:args))* 을/를? 기준으로 하는 ,?)? " +
	"(N:ground (그리고 N:ground)* 을/를? 근거로 하는 ,?)? " +
	"(가중치 D:weight 의? ,?)? " +
	"(실패를/검토를/실패_를/검토_를:level 보고하는 ,?)? "

// The sentence-form patterns (compilePatternKo notation). A particle slot
// accepts both members of its 받침 pair; a slot marked ? may be omitted. The
// boundary markers — 면/이면 of a condition, 이/가 아니면, 로/으로 after an
// argument block, 해서 and 에 around the output block — are never optional.
var (
	// doPatKo: [`C` | `별칭`.`C` (면 | 이/가 아니면 | 확신 N% 문턱)] [한 번만] [{…} 로] FUNC (한다 | 해서 {…} 에 쓴다).
	doPatKo = compilePatternKo("(R:cond (면/이면 | 이/가 아니면:neg | 확신 (P:pct | D:pct %) W:op))? " +
		"한_번만/한번만:once? (B:args 로/으로)? R:fn (한다 | 해서 B:out (에_쓴다/에쓴다))")
	// requirePatKo: `f` 는 필수다[, 타입 T].
	requirePatKo = compilePatternKo("N:field 은/는? 필수다 (,? 타입 (R:type | W:type))?")
	// nodePatKo: `X` 는 [관형절…] [FUNC 쓰는 | `Y` 판정 쓰는] (일반|반박|예외) 규칙이다.
	nodePatKo = compilePatternKo("N:name 은/는? " + modsPatKo + "(R:fn 쓰는 | (C:list 의 (모든 N:all 이/가 | N:any 중 하나라도))? R:check 판정 쓰는)? 일반/반박/예외:role 규칙이다")
	// hostRulePatKo: `n` 은 [관형절…] (FUNC | `Y` 판정) 쓰는 규칙이다.
	hostRulePatKo = compilePatternKo("N:name 은/는? " + modsPatKo + "(R:fn 쓰는 | R:check 판정 쓰는) 규칙이다")
	// attackPatKo: `Y` 면 `X` 무효다.
	supportPatKo      = compilePatternKo("N:attacker 면/이면 N:target 을/를? 지지한다")
	forceSupportPatKo = compilePatternKo("N:attacker 면/이면 N:target 을/를? D:force 의? 세기로 지지한다")
	attackPatKo       = compilePatternKo("N:attacker 면/이면 N:target 무효다")
	// forceAttackPatKo: `Y` 면 `X` 를 F의 세기로 공격한다.
	forceAttackPatKo = compilePatternKo("N:attacker 면/이면 N:target 을/를? D:force 의? 세기로 공격한다")
	// supersedePatKo: `X` 면 `Y` 배제한다.
	supersedePatKo = compilePatternKo("N:superseder 면/이면 N:superseded 배제한다")
	// seePatKo: `p` 는 `path` 에서 참조한다.
	seePatKo = compilePatternKo("N:alias 은/는? N:path 에서? 참조한다")
	// subjectPatKo: 이 문서는 `p` 의 `d` 이다 (package p, document d).
	subjectPatKo = compilePatternKo("이_문서는 N:pkg 의 N:name 이다")
	// oldSubjectPatKo: the removed one-name form 이 문서는 `x` 이다.
	oldSubjectPatKo = compilePatternKo("이_문서는 N:name 이다")
	// caseHeadPatKo: `X` 의 경우에.
	caseHeadPatKo     = compilePatternKo("N:name 의? 경우에")
	abstractCasePatKo = compilePatternKo("N:name 의? 경우를 정하라")
	// endpointHeadPatKo: `X` 를 한다면.
	endpointHeadPatKo = compilePatternKo("N:name 을/를? 한다면")
	// fieldPatKo: `f` 를 가진다, 타입 T.
	fieldPatKo = compilePatternKo("N:name 을/를? 가진다 ,? 타입 (R:type | W:type)")
	// defPatKo: `x` 는 <값> 을 뜻한다 [꼬리] — the value is read verbatim
	// (constant, JSON string list, or 다음 for a struct head).
	defPatKo = compilePatternKo("N:name 은/는? A:value+ 뜻한다 A:tail*")
	// defTailPatKo: the ', 타입 <심볼>' tail of a constant definition.
	defTailPatKo = compilePatternKo(",? 타입 R:spec")
	// fileDefPatKo: `x` 는 `loader` 을 "./x.json" 파일에서 읽는다.
	fileDefPatKo = compilePatternKo("N:name 은/는? N:loader 을/를? S:file? 파일에서 읽는다")
	// chainPatKo: `A` > `B` > `C` 순서로 배제한다.
	chainPatKo = compilePatternKo("N:name (> N:name)+ 순서로 배제한다")
)
