# 도서관 대출 갱신 심사

회원의 연체 이력과 대기 예약 상태를 종합해 대출 갱신 가능 여부를 판정한다.
원자 판정(비교 하나)은 `tangdown:Rules`가 `expression` rule 함수로 선언하고,
그 조합(그리고·또는·아니면)은 사안이 맡는다 — "그리고"는 일반 규칙과 그것을
무효로 하는 예외 규칙으로 표현한다. "또는"은 각 대안이 기본 거부를 무효로 하는 구조다.
다른 사안의 판정은 `checking`으로 합성한다. 결론은 evaluate가 낸다.

`no blocking overdue`는 "(연체 0건 그리고 골드 회원) 또는 연체 2건 미만"이다:
- `is clean gold member` — `no overdue`(일반) 를 `not gold member`(예외) 가 무효로 한다.
- `has no blocking overdue` — `clean gold`(`is clean gold member` 판정) 또는 `few overdue`.

검증 포인트:
- `checking`이 참조하는 사안은 판정만 한다 — 업무 `process renewal`의 효과는
  `ProcessSummary` 하나뿐이고, `can renew loan`을 조건으로 쓰는 업무 `renew`의
  `stampRenewal`/`RenewalResult`는 거기 포함되지 않는다.

## tangdown:Subject
- this document is `library` of `test`

## tangdown:See
- see `catalog` from `library/catalog`
- see `log` from `tangdown/log`
- see `expression` from `tangstd/expression`

## tangdown:Definitions
- `long term membership years` means 3 as `catalog`.`Threshold`

## tangdown:Rules
- `eligible` uses `expression`.`IsTrue` with {value: true}
- `default denial` uses `expression`.`IsTrue` with {value: true}
- `no overdue` uses `expression`.`IsAtMost` with {value: ctx["overdue count"], target: 0}
- `not gold member` uses `expression`.`NotEquals` with {value: ctx["membership tier"], target: "gold"}
- `few overdue` uses `expression`.`IsLessThan` with {value: ctx["overdue count"], target: 2}
- `has pending hold from others` uses `expression`.`NotEquals` with {value: ctx["hold conflict"], target: "none"}

## tangdown:Cases
- in case of `is clean gold member`
  1. `no overdue` is a general rule
  2. `not gold member` is an except rule
  3. don't `no overdue` when `not gold member`

- in case of `has no blocking overdue`
  1. `eligible` is a general rule
  2. `default denial` is an except rule
  3. `clean gold` is an except rule checking `is clean gold member`
  4. `few overdue` is an except rule
  5. don't `eligible` when `default denial`
  6. don't `default denial` when `clean gold`
  7. don't `default denial` when `few overdue`

- in case of `can renew loan`
  1. `member id` is required
  2. `book id` is required
  3. `eligible` is a general rule
  4. `default denial` is an except rule
  5. `catalog record exists` is an except rule using `catalog`.`recordExists`
  6. `no blocking overdue` is an except rule checking `has no blocking overdue`
  7. don't `eligible` when `default denial`
  8. don't `default denial` when `catalog record exists`
  9. don't `default denial` when `no blocking overdue`
  10. `has pending hold from others` is a counter rule
  11. don't `eligible` when `has pending hold from others`

- in case of `can waive late fee`
  1. `member id` is required
  2. `long term member` is a general rule using `catalog`.`isLongTermMember` with `long term membership years`

- in case of `can process renewal request`
  1. `member id` is required
  2. `book id` is required
  3. `eligible` is a general rule
  4. `default denial` is an except rule
  5. `renewal allowed` is an except rule checking `can renew loan`
  6. `fee waived` is an except rule checking `can waive late fee`
  7. don't `eligible` when `default denial`
  8. don't `default denial` when `renewal allowed`
  9. don't `default denial` when `fee waived`

## tangdown:Provides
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
