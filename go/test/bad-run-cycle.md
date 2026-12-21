# [의도적 위반] 순환 run 캐스케이드

예전에는 Cases가 비순환 DAG여야 했고(§비순환 제약, `checkRunCycle`), 이
문서는 `can start a`가 `can start b`를 `run`하고 `can start b`가 다시 `can
start a`를 `run`하는 순환으로 그 거부를 검증했다. 지금은 사안(case)이 판정만
하므로 사안 본문의 `run` 자체가 파서 에러이고, 사안 사이의 run 순환은 더 이상
쓸 수 없다. 같은 `run` 줄을 그대로 두어 그 거부를 검증한다.

기대: `tangdown encode test/bad-run-cycle.md` 는 0이 아닌 종료
코드로 실패하고(파서 단계), 메시지에
`case "can start a": a case only judges` 가 포함되어야 한다.

## tangdown:Subject
- this document is `badcycle` of `test`

## tangdown:See
- see `x` from `cycle/x`

## tangdown:Cases
- in case of `can start a`
  1. `flag` is a general rule using `x`.`isFlagged`
  2. run `can start b` when `flag`

- in case of `can start b`
  1. `flag` is a general rule using `x`.`isFlagged`
  2. run `can start a` when `flag`

## tangdown:Provides
- provides `start`
  1. `flag` is required
