# [의도적 위반] 섹션 순서 위반

일곱 섹션의 순서는 Subject → See → Definitions → Rules → Cases → Provides
→ Internal 로 고정이다(§일곱 섹션, `ParseSource`의 `sectionOrderIndex`
검사). 여기서는 `tangdown:Provides`를 `tangdown:Cases`보다 앞에 두어 파서가
정확히 거부하는지 검증한다.

기대: `tangdown check md test/bad-section-order.md` 는 0이 아닌
종료 코드로 실패하고, 메시지에 `tangdown:Cases appears out of order` 가
포함되어야 한다(파서 단계 에러 — `Validate` 이전에 `parser.Parse`에서
멈춘다).

## tangdown:Subject
- this document is `badorder` of `test`

## tangdown:Provides
- provides `dummy`
  1. `x` is required

## tangdown:Cases
- in case of `can do thing`
  1. `x` is required
