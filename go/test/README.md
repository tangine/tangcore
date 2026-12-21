# test/ — TANGEUL v0.3 검증용 예제 문서

`pkg/{ast,parser,validate,effects,gen}` + `pkg/check`
구현을 스펙(`files/TANGDOWN문법v0.3.md`, 읽기 전용)에 없는 새 도메인으로 검증하는
예제 모음이다. `pkg/parser/testdata/{americano,access,transfer}.md`의
예시는 재사용하지 않았다.

아래 명령은 `tangcore/go`에서 실행한다. [CLI 빌드 방법](../README.ko.md#설치)에 따라 `tangdown`를 먼저 빌드한다. `check md`와 `gen`은 마크다운을 직접 읽을 수 있다. 스트림 예제는 `encode`로 변환한 뒤 실행한다.

```
$ tangdown encode test/<file>.md -o /tmp/<file>.geul
$ tangdown <sub> /tmp/<file>.geul ...
```

아래 개별 예시의 코드 블록은 Phase 007 이전의 직접 `.md` 실행 형태를 그대로
남겼다(설명하는 **의미**는 불변이다). 재현할 때는 위 2단계로 바꿔 실행하면
동일한 출력이 나오며, 다만 `.geul` 스트림은 저작 줄 번호를 담지 않으므로
`check` 단계 진단의 `path:line`이 `<file>.geul:0`으로 정규화되는 점만 다르다
(Phase 008 step 5 재검증 로그는 문서 하단 참조).

지금 `tangdown check md`는 `.md`를 그대로 받고(`tangdown check md test/<file>.md`, 언어는
`## tangdown:` 섹션 머리로 정한다), 디렉터리를 주면 그 아래 TANGDOWN 패키지를 모두
재귀로 패키지 검사한다. 진단은 한 줄에 하나씩 `path:line:col: CODE severity:
message` 꼴이다(MANUAL.md §Commands). 아래 기록의 `check` 출력은 그 전의
`path:line: message` 꼴이다. `test/`를 통째로 주면 이 폴더 전체가 한
패키지가 되어 패키지 규칙(문서 사이 이름 중복 TGV-030·031 등)이 걸리므로, 예제는 파일 하나씩 검사한다.

## 현재 상태 — 사안은 판정만 한다

문법이 바뀌어 사안(`tangdown:Cases`/`tangdown:사안`)은 판정만 한다. 사안 본문의
`do`/`undo`/`run`은 파서 에러이고, `do`는 업무(`tangdown:Provides`/`tangdown:업무`)
본문에 `do F when `C`` / `` `C` 면 `F` 한다 `` 꼴로 쓴다(`C`는 같은 문서의 사안
이름, 부정은 `unless` / `아니면`, 조건 없는 `do F` / `` `F` 한다 ``도 된다).
업무 본문에는 `is required`/`필수다` 선언과 `do` 문장만 오고, 내부
(`tangdown:Internal`/`tangdown:내부`) 본문에는 `do` 문장만 온다. `run`/`check`
(`진행한다`/`판정한다`)는 없어져 업무·내부 어디서도 받지 않는다. 사안·업무·
내부 본문 항목은 `1. `, `2. `, … 번호 목록이다.

말뭉치는 이 문법으로 옮겨져 있다. 사안에 있던 `do`는 그 사안을 돌리던 업무의
본문으로 옮겨 그 사안을 조건으로 삼았고, `undo`와 사안 사이 `run` 간선,
업무의 `run`/`check`는 빠졌고, 내부의 `run`/`check`는 그 사안을 조건으로 한
`do` 문장으로 바뀌었다. 그 결과:

- 정상 문서 7종(`library-renewal`, `newsletter-tick-{warn,fixed,ko}`,
  `order-saga{,-ko}`, `factory-line-cascade`)은 모두 업무 본문에 `do`가 있어
  `tangdown encode`가 `tangeul/stream: provides "X": a do statement cannot be
  encoded: GEUL TOULMIN has no slot for a provides do statement`로 거부한다.
  따라서 `.geul` 위의 `check`/`effects`/`gen`/`decode`는 지금 이 문서들
  그대로는 돌릴 수 없다. 시험(`pkg/check`의 `TestEncodeDecodeEN`,
  `TestKoE2E`)은 이 거부를 확인한 뒤, 업무 본문의 `do`만 뺀 판정 부분으로
  encode → check → (effects) → gen → decode 바이트 항등을 확인한다.
  `pkg/gen`의 `TestCompileExampleDocs`는 메모리 AST에서 정상 문서 전부(업무 `do`
  포함)를 생성해 `go build`한다.
- `effects`는 업무·내부 본문의 `do` 문장을 소스 순서로 나열한다(사안은 판정만
  하므로 기여하지 않는다).
- 아래 "정상 문서" 각 절의 `check`/`effects` 출력, Lint 경고, 보상(undo) 체인
  설명은 문법 변경 **이전의 기록**이다. 특히 `newsletter-tick-warn`의 틱 멱등성
  경고는 이제 내부 본문의 `do`에 대해 난다(`internal line N: do mailer.sendDigest
  has no once guard and runs on every tangdown:Internal trigger`) — 아래 기록의 문구와 다르다.
  `order-saga`의 `undo` 보상 체인, `factory-line-cascade`의 4단계 `run`
  캐스케이드(지금은 네 `do`가 각자 자기 사안을 조건으로 독립 발화), 두 문서의
  check 전용 엔드포인트(`diagnostics`, `renewal eligibility` — 지금은 `필수`
  선언만 남음)도 지금 문서에는 없다. 도달하지 않던 사안의 `do`
  (`log.AlertOps`, `catalog.waiveLateFee`)는 원래 발화하지 않았으므로 뺐다.
- 위반 문서 3종은 모두 파서 단계(encode)에서 거부된다(아래 표).

미정(아직 구현·결정되지 않음):

- 업무·내부 본문의 `undo`/보상 — 지금은 `provides "X": undo is not accepted in a
  body`로 거부한다.
- 업무·내부 `do`의 encode(`.geul`) — stream 에러로 거부한다.

## 정상 문서 (기록: 문법 변경 이전에 check 통과)

### 1. `library-renewal.md` — checking 합성 + 사안으로 조합한 원자 판정

도서관 대출 갱신 심사. `tangdown:Rules`는 원자 판정 4개(`no overdue`, `not gold
member`, `few overdue`, `has pending hold from others`)를 `expression` rule
함수(`IsAtMost`·`NotEquals`·`IsLessThan`)를 쓰는 호스트 규칙으로 선언하고,
그 조합은 사안이 맡는다: "그리고"는 `is clean gold member`(일반 규칙
`no overdue`를 예외 규칙 `not gold member`가 무효로 함), "또는"은 `has no
blocking overdue`의 일반 규칙 둘(`is clean gold member` 판정, `few overdue`),
"아니면"은 `NotEquals`다. Cases는 같은 이름의 노드로 Rules를 참조한다. `can
process renewal request`는 `checking`으로 `can renew loan`/`can waive late
fee` 두 판정을 순수 합성한다. (예전에는 Rules의 `either`/`and`/`or`/`not`
조건식으로 썼으나 그 문법은 없어졌다.)

검증한 것:
- `check test/library-renewal.md` → `ok` (경고 없음)
- `effects ... "renew"` → `catalog.stampRenewal once`, `log.RenewalResult` 2건
- `effects ... "renewal eligibility"` (check 엔드포인트) → **공집합**
- `effects ... "process renewal"` → `log.ProcessSummary` 1건만. `can renew
  loan`의 `stampRenewal`/`RenewalResult`는 **포함되지 않음** — `checking`
  경로가 Evaluate로 컴파일되어 순수하다는 것을 직접 확인

```
$ tangdown check md test/library-renewal.md
ok

$ tangdown effects test/library-renewal.md "renew"
do catalog.stampRenewal once (can renew loan / no blocking overdue)
do log.RenewalResult         (can renew loan / no blocking overdue)

$ tangdown effects test/library-renewal.md "renewal eligibility"
(공집합 — check 엔드포인트는 항상 부수효과 0)

$ tangdown effects test/library-renewal.md "process renewal"
do log.ProcessSummary  (can process renewal request / renewal allowed)
```

### 2/3. `newsletter-tick-warn.md` / `newsletter-tick-fixed.md` — once 없는 do의 Lint 경고 대비

같은 시나리오(구독 다이제스트 발송)를 두 파일로 대비시켰다.

- `newsletter-tick-warn.md`: `tangdown:Internal`의 `every 15m`이 `can send
  digest`를 직접 `run`하는데, 그 안의 `do mailer.sendDigest`에 `once`도
  완료 가드도 없다 → **Lint 경고 발생**(§틱 멱등성 요구). 경고는 에러가
  아니므로 `check`는 여전히 exit 0.
- `newsletter-tick-fixed.md`: 같은 `do`에 `once`를 붙이고, 추가로 `already
  sent today`라는 counter 노드 + `don't` 무력화 간선으로 "완료 상태를
  반영하는 가드"(§틱 멱등성 요구의 (c))까지 이중으로 방어한다 → 경고 0건.

```
$ tangdown check md test/newsletter-tick-warn.md
test/newsletter-tick-warn.md:24: warning: case "can send digest" do mailer.sendDigest has no once guard and is reachable from tangdown:Internal
ok

$ tangdown check md test/newsletter-tick-fixed.md
ok
```

**구현 관찰(스펙과의 미묘한 차이, 버그는 아님)**: 스펙 §틱 멱등성 요구는
무가드 `do`가 (a)멱등, (b)`once`, (c)완료 가드 중 하나로 보호되면 안전하다고
서술하지만, 실제 Lint 구현(`validate/unguardedDoWarnings`)은
**오직 `once` 플래그만** 검사한다 — (a)/(c)로 실질적으로 보호되는 `do`라도
`once`가 없으면 여전히 경고한다. `newsletter-tick-fixed.md`에서 `already
sent today` counter 가드를 걸어도 `logDigestSent`에 `once`를 빼면 경고가
그대로 뜨는 것으로 직접 확인했다(재현: 해당 줄에서 `once`만 제거하고
`check` 재실행). 문서화된 (a)/(c) 경로는 현재 Lint가 정적으로 인식하지
못하는 것으로 보인다 — 요구사항 문서 자체의 정확성 판단은 이 검증 작업
범위 밖이라 별도 보고로만 남긴다.

### 4. `order-saga.md` — 3단계 이상의 saga 보상 체인

재고 차감 → 결제 → 배송 예약, 3개 case가 `run` 캐스케이드로 연결된 하나의
최상위 Run 패스. 각 단계 `do`마다 `undo`가 걸려 있어 보상 스택 하나를
캐스케이드 전체가 공유한다(§undo 간선 구현 노트).

```
$ tangdown check md test/order-saga.md
ok

$ tangdown effects test/order-saga.md "place order"
do   inventory.reserve   once (can reserve inventory / stock available)
undo inventory.release        (can reserve inventory / stock available)
do   payment.charge      once (can charge payment / payment method valid)
undo payment.refund           (can charge payment / payment method valid)
do   shipping.bookSlot   once (can book shipment / address deliverable)
undo shipping.cancelSlot      (can book shipment / address deliverable)
do   log.OrderComplete        (can book shipment / address deliverable)
```

**이 문서로 실제 버그를 하나 발견했다 — 아래 "발견된 버그" 절 참고.**
`can book shipment` case의 `address deliverable` 노드는 `do bookSlot once`
→ `undo cancelSlot` → `do log.OrderComplete` 순서로 선언되어 있다(스펙
문법상 완전히 유효). 코드 생성기는 같은 노드의 모든 `do`를 먼저 실행하고
그 다음에야 `undo`를 무장하므로, `bookSlot`이 성공한 뒤 `OrderComplete`가
실패하면 `cancelSlot` 보상이 전혀 무장되지 않는다.

### 5. `factory-line-cascade.md` — run 캐스케이드 4레벨 + checking 케이스 분리

전원 투입 → 가압 → 승온 → 생산 시작(캐스케이드 4레벨). 진동 이상 감지는
별도 case(`can flag anomaly`, 자기 `do log.AlertOps`를 가짐)로 분리해
생산 시작 case에서 `checking`으로만 참조한다.

```
$ tangdown check md test/factory-line-cascade.md
ok

$ tangdown effects test/factory-line-cascade.md "start line"
do plc.energize          once (can power on / breaker closed)
do plc.openValve         once (can pressurize / pressure in range)
do plc.enableHeater      once (can heat / temperature in range)
do plc.startLine         once (can start production / ready to produce)
do log.ProductionStarted      (can start production / ready to produce)

$ tangdown effects test/factory-line-cascade.md "diagnostics"
(공집합)
```

`start line`의 effect summary에 `log.AlertOps`(checking 전용 참조)가
**포함되지 않음**을 확인했고, `can flag anomaly`를 직접 `check`로 노출하는
`diagnostics` 엔드포인트의 effect summary가 (그 case 자신이 `do`를 가짐에도
불구하고) 공집합임을 확인했다 — 스펙의 두 MUST 요구사항을 모두 직접
검증한다.

### gen (기록: 모든 정상 문서 공통)

다섯 정상 문서 전부 `tangdown gen test/<file>.md`가 exit 0으로
Go 소스를 stdout에 출력했고, `Generate` 내부에서 이미 `go/format.Source`를
거치므로 별도로 `gofmt -l`을 걸어도 변경 사항 없음(포맷 완료 상태)을
재확인했다. `order-saga.md`는 실제로 격리된 임시 모듈에 손으로 쓴 stub
패키지(`inventory`/`payment`/`shipping`/`log`)를 붙여 `go build`까지 통과함을
확인했다(아래 "발견된 버그" 재현 사례와 같은 방식, `gen`의
`TestCompileSyntheticDoc`이 쓰는 것과 동일한 replace-모듈 기법).

## 위반 문서 (정확한 에러로 거부되어야 함)

`bad-undo-without-do.md`와 `bad-run-cycle.md`는 예전에는 `validate`의
`checkUndoRequiresDo`/`checkRunCycle`이 잡던 위반이었다. 사안이 판정만 하게 된
뒤로는 사안 본문의 `undo`/`run` 자체가 파서 에러이므로, 같은 줄을 그대로 두고 그
거부를 검증한다. 세 파일 모두 파서 단계에서 멈추므로 `encode`가 원본 `.md`의 줄
번호와 함께 실패한다.

| 파일 | 위반 종류 | 검증 단계 | 실제 에러 메시지 |
|---|---|---|---|
| `bad-undo-without-do.md` | 사안 본문의 `undo` | 파서 (encode) | `case "can refund": a case only judges; do/run/undo statements are not allowed in a case (write do in a provides body)` |
| `bad-run-cycle.md` | 사안 본문의 `run` (예전의 A→B→A 순환) | 파서 (encode) | `case "can start a": a case only judges; …` (`can start b`도 같은 에러) |
| `bad-section-order.md` | 섹션 순서 위반 (Provides가 Cases보다 앞) | 파서 (encode) | `tangdown:Cases appears out of order` |

```
$ tangdown encode test/bad-undo-without-do.md -o /tmp/x.geul
test/bad-undo-without-do.md:23: case "can refund": a case only judges; do/run/undo statements are not allowed in a case (write do in a provides body)
(exit 1)

$ tangdown encode test/bad-run-cycle.md -o /tmp/x.geul
test/bad-run-cycle.md:22: case "can start a": a case only judges; do/run/undo statements are not allowed in a case (write do in a provides body)
test/bad-run-cycle.md:26: case "can start b": a case only judges; do/run/undo statements are not allowed in a case (write do in a provides body)
(exit 1)

$ tangdown encode test/bad-section-order.md -o /tmp/x.geul
test/bad-section-order.md:20: tangdown:Cases appears out of order
(exit 1)
```

## 발견된 버그 (기록) — 같은 노드의 undo가 뒤따르는 do의 실패로 인해 무장되지 않음

> **해결됨.** 지금 코드 생성기는 `pkg/gen/write_node_execs.go`(`writeNodeExecs`)가 한
> 노드의 `do`/`undo`를 문서 순서대로 내며 각 `undo`를 그 자리에서 무장하므로,
> 아래 `do A once` → `undo A'` → `do B`에서 `B`가 실패해도 `A'`가 보상된다.
> 아래 본문은 발견 당시의 기록이다(함수 이름 `writeDoStatements`/`writeUndoPushes`는
> 지금 코드에 없다).

**증상**: 한 노드에 `do A once` → `undo A'` → `do B` 순서로 선언되면(문법상
완전히 유효 — `order-saga.md`의 `can book shipment`가 정확히 이 모양이다),
`A`가 성공한 뒤 `B`가 실패할 경우 `A'`(A의 보상)가 **전혀 무장되지 않는다**.
스펙 §undo 간선은 "노드의 `do`가 성공 완료된 **직후** 보상이 무장된다"고
명시하고, 원칙 12는 "실패는 침묵하지 않는다 — 보상하거나 사람에게 올린다"고
못박는다. 그러나 실제로는 `A`의 실제 부수효과(예: 배송 슬롯 예약)가 이미
세상에 반영된 채로, 보상도 REVIEW 승급도 없이 조용히 원래 에러만 반환된다.

**원인 (코드 레벨)**: `pkg/gen/render_node_exec_block.go`가 한
노드의 실행 블록을 만들 때 `writeDoStatements`(그 노드의 모든 `do`를
문서 순서로, 각각 실패 시 즉시 `return err`)를 먼저 전부 쓰고, 그 다음에야
`writeUndoPushes`(그 노드의 모든 `undo`를 무조건 push)를 쓴다
(`write_undo_pushes.go`의 주석: "armed unconditionally once control
reaches this point in the handler — i.e. after every do on the node has
already succeeded"). 즉 실제 무장 시점은 "**그 do 직후**"가 아니라 "**그
노드의 모든 do가 끝난 후**"다. 같은 노드에 `do`가 하나뿐이면 두 표현이
같아 문제가 드러나지 않지만(스펙의 계좌이체 예시, `access`/`americano`
예시가 전부 이 패턴), 같은 노드에 `undo`로 보호받는 `do` 뒤에 **보호받지
않는 또 다른 `do`가 이어지면** 그 사이에서 조용한 데이터 유실이 생긴다.

**최소 재현 사례** (저장소 밖 스크래치 디렉터리에서 실제로 빌드·실행해
확인함 — `tangdown`(루트)은 수정하지 않았다):

```
## tangdown:Subject
- this document is `repro` of `test`

## tangdown:See
- see `ext` from `repro/ext`

## tangdown:Cases
- in case of `can run`
  - `x` is required
  - `trigger` is a general rule using `ext`.`Always`
  - do `ext`.`StepA` once when `trigger`
  - undo `ext`.`UndoA` when `trigger`
  - do `ext`.`StepB` when `trigger`

## tangdown:Provides
- provides `go`
  - `x` is required
  - run `can run`
```

`ext.Always`는 항상 true, `ext.StepA`는 성공(실제 부수효과 있음),
`ext.StepB`는 항상 에러 반환, `ext.UndoA`는 보상(성공 시 로그 출력)이라고
하면, 생성된 `Go(ctx)` 실행 결과는:

```
StepA: ran (side effect applied)
Go() returned error: runOn "Always": StepB: boom
```

`UndoA: COMPENSATION FIRED`가 **한 번도 출력되지 않는다** — `StepA`의
효과는 세상에 남은 채, 보상도 REVIEW 승급도 없이 조용히 에러만 반환된다.

이 재현은 `test/order-saga.md`를 검증 문서로 그대로 두고(문법상 유효한
정상 문서이므로 수정하지 않음) 별도로 최소화한 것이다. `tangdown`(루트) 프로덕션
코드는 이번 작업에서 수정하지 않았다(요청 범위 밖 — 버그 수정은 별도
작업으로 남긴다). 수정한다면 `write_undo_pushes`를 각 `do`문 **직후**로
옮기거나(도큐먼트 선언 순서와 무관하게, do–undo 페어 단위로 인터리브),
동일 노드에 `undo`로 보호되는 `do`가 있고 그 뒤에 무가드 `do`가 이어지면
파서/린트 경고를 추가하는 방향이 될 것이다.

## TANGEUL 경로 재검증 (기록: Phase 008 step 5)

EN 인코더(plans/tangdown-en) 완성 후, 위 8개 예제를 `encode → check`(위반 문서는
거부, 정상 문서는 추가로 `effects`/`decode`)로 재검증했다. 결과는 직접 `.md`
파싱 경로와 **동일**하며, 아래 두 지점만 표면적으로 달라진다.

- **줄 번호 정규화**: `.geul` 스트림은 저작 줄 번호를 담지 않으므로,
  `check` 단계에서 발화하는 경고·에러의 `path:line`이 `<file>.geul:0`으로
  나온다. 예: `bad-undo-without-do`는 `...:22:`가 아니라 `...geul:0:`,
  `bad-run-cycle`는 `...:18:`이 아니라 `...geul:0:`, `newsletter-tick-warn`의
  Lint 경고도 `...geul:0:`. 메시지 본문과 지목 대상은 완전히 동일하다.
- **bad-section-order는 encode 단계에서 잡힌다**: 섹션 순서 위반은 파서
  (`parser.ParseSource`)가 `.geul` 흡수 **이전**에 거부하므로 `check`까지
  가지 못하고 `encode`가 실패한다. 이 경우 원본 `.md`를 파싱하는 시점이라
  줄 번호가 보존된다(`test/bad-section-order.md:20:`).

```
$ tangdown encode test/bad-undo-without-do.md -o /tmp/x.geul
$ tangdown check md /tmp/x.geul
/tmp/x.geul:0: case "can refund": undo when "balance sufficient" has no preceding do on that node
(exit 1)

$ tangdown encode test/bad-run-cycle.md -o /tmp/x.geul
$ tangdown check md /tmp/x.geul
/tmp/x.geul:0: run cycle detected at "can start a": "can start a" -> "can start b" -> "can start a"
(exit 1)

$ tangdown encode test/bad-section-order.md -o /tmp/x.geul
test/bad-section-order.md:20: tangdown:Cases appears out of order
(exit 1 — encode 단계에서 거부, check까지 도달하지 못함)
```

정상 5종은 모두 `encode`(exit 0) → `check`(정상: `ok`, warn 문서는 위 경고 1건 +
`ok`) → `effects`가 위 각 절의 출력을 그대로 재현했고, `decode`로 원본 `.md`와
바이트 항등을 재확인했다(모드 1). 세 위반 문서는 모두 기존과 동일한 위반을
동일한 메시지로 보고했다.

## 한국어 감사 표면 재검증 (기록: plans/tangdown-ko Phase 007)

KO 코덱(`codec/ko`) 완성 후, 한국어 저작 표면(서술어형 정규형)이
`encode`로 `.geul`에 흡수되면 EN 경로와 **동일한 AST**로 실행됨을 두 예제로
재현했다. 도메인 식별자(백틱 안의 case/함수 이름)는 영어 코드베이스를 그대로
가리키고, 문장 골격만 한국어다 — 그래서 `effects`/`gen` 산출이 영어판과 같다.

- `order-saga-ko.md` — `order-saga.md`의 한국어판(saga 보상 체인). `encode` →
  `check`(ok) → `effects "place order"`가 영어판과 **동일한 do/undo 목록**을
  내고, `decode`(모드 1)가 원본과 바이트 항등이다.
- `newsletter-tick-ko.md` — `newsletter-tick-warn.md`의 한국어판. `tangdown:내부`의
  `매 15분마다`가 무가드 `do`(`mailer.sendDigest`, `한 번만` 없음)를 재-Run하므로
  `check`가 틱 멱등성 Lint 경고를 그대로 발화한다(경고이므로 exit 0).

```
$ tangdown encode test/order-saga-ko.md -o /tmp/saga-ko.geul
$ tangdown check md /tmp/saga-ko.geul                 # ok
$ tangdown effects /tmp/saga-ko.geul "place order" # order-saga.md와 동일
$ tangdown decode /tmp/saga-ko.geul | diff - test/order-saga-ko.md  # 차이 없음

$ tangdown encode test/newsletter-tick-ko.md -o /tmp/news-ko.geul
$ tangdown check md /tmp/news-ko.geul
/tmp/news-ko.geul:0: warning: case "can send digest" do mailer.sendDigest has no once guard and is reachable from tangdown:Internal
ok
```

교차 로케일(모드 2)도 확인했다: `decode --locale en`은 KO 저작 `.geul`을
영어 정규형으로, `decode --locale ko`는 EN 저작 `.geul`을 한국어 정규형으로
재생성한다(산문 블록은 verbatim 유지, statement만 대상 로케일로 재렌더).

## 파일 목록

```
test/
├── README.md                      (이 파일)
├── library-renewal.md             (a) checking + 사안으로 조합한 expression 원자 판정
├── newsletter-tick-warn.md        (b) once 없는 do (Lint 경고는 지금 재현 안 됨 — 미정)
├── newsletter-tick-fixed.md       (b) once + 완료 가드로 고친 버전
├── order-saga.md                  (c) 3단계 saga (보상 undo는 빠짐 — 미정)
├── factory-line-cascade.md        (d) 4단계 do + checking 분리 case (run 캐스케이드는 빠짐)
├── bad-undo-without-do.md         (e) 위반: 사안 본문의 undo (파서)
├── bad-run-cycle.md               (e) 위반: 사안 본문의 run (파서)
├── bad-section-order.md           (e) 위반: 섹션 순서 위반
├── order-saga-ko.md               (f) order-saga.md의 한국어 감사 표면판
└── newsletter-tick-ko.md          (f) newsletter-tick-warn.md의 한국어판
```
