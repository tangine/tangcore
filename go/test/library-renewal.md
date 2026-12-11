# 도서관 대출 갱신 심사

회원의 연체 이력과 대기 예약 상태를 종합해 대출 갱신 가능 여부를 판정한다.
원자 판정(비교 하나)은 `tango:Rules`가 `expression` rule 함수로 선언하고,
그 조합(그리고·또는·아니면)은 사안이 맡는다 — "그리고"는 일반 규칙과 그것을
무효로 하는 예외 규칙, "또는"은 한 사안의 일반 규칙 여럿(가장 큰 판정값),
다른 사안의 판정은 `checking`으로 합성한다. 결론은 evaluate가 낸다.

`no blocking overdue`는 "(연체 0건 그리고 골드 회원) 또는 연체 2건 미만"이다:
- `is clean gold member` — `no overdue`(일반) 를 `not gold member`(예외) 가 무효로 한다.
- `has no blocking overdue` — `clean gold`(`is clean gold member` 판정) 또는 `few overdue`.

검증 포인트:
- `checking`이 참조하는 사안은 판정만 한다 — 업무 `process renewal`의 효과는
  `ProcessSummary` 하나뿐이고, `can renew loan`을 조건으로 쓰는 업무 `renew`의
  `stampRenewal`/`RenewalResult`는 거기 포함되지 않는다.

## tango:Subject
- this document is `library` of `test`

## tango:See
- see `catalog` from `library/catalog`
- see `log` from `tango/log`
- see `expression` from `github.com/toulminhq/tangostd/go/expression`

## tango:Definitions
- `long term membership years` means 3 as `catalog`.`Threshold`

## tango:Rules
- `no overdue` uses `expression`.`IsAtMost` with {value: ctx["overdue count"], target: 0}
- `not gold member` uses `expression`.`NotEquals` with {value: ctx["membership tier"], target: "gold"}
- `few overdue` uses `expression`.`IsLessThan` with {value: ctx["overdue count"], target: 2}
- `has pending hold from others` uses `expression`.`NotEquals` with {value: ctx["hold conflict"], target: "none"}

## tango:Cases
- in case of `is clean gold member`
  1. `no overdue` is a general rule
  2. `not gold member` is an except rule
  3. don't `no overdue` when `not gold member`

- in case of `has no blocking overdue`
  1. `clean gold` is a general rule checking `is clean gold member`
  2. `few overdue` is a general rule

- in case of `can renew loan`
  1. `member id` is required
  2. `book id` is required
  3. `catalog record exists` is a general rule using `catalog`.`recordExists`
  4. `no blocking overdue` is a general rule checking `has no blocking overdue`
  5. `has pending hold from others` is a counter rule
  6. don't `no blocking overdue` when `has pending hold from others`
  7. don't `catalog record exists` when `has pending hold from others`

- in case of `can waive late fee`
  1. `member id` is required
  2. `long term member` is a general rule using `catalog`.`isLongTermMember` with `long term membership years`

- in case of `can process renewal request`
  1. `member id` is required
  2. `book id` is required
  3. `renewal allowed` is a general rule checking `can renew loan`
  4. `fee waived` is a general rule checking `can waive late fee`

## tango:Provides
- provides `renew`
  1. `member id` is required
  2. `book id` is required
  3. do `catalog`.`stampRenewal` once when `can renew loan` if at least 60% certain
  4. do `log`.`RenewalResult` when `can renew loan`
- provides `renewal eligibility`
  1. `member id` is required
  2. `book id` is required
- provides `process renewal`
  1. `member id` is required
  2. `book id` is required
  3. do `log`.`ProcessSummary` when `can process renewal request`
