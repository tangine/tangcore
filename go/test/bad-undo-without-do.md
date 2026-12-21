# [의도적 위반] undo without do

예전에는 `undo`가 같은 case 안에서 같은 노드에 선행하는 `do`를 요구했고
(`checkUndoRequiresDo`), 이 문서는 `balance sufficient` 노드에 `do` 없이
`undo`만 걸어 그 거부를 검증했다. 지금은 사안(case)이 판정만 하므로 사안
본문의 `do`/`undo`/`run` 자체가 파서 에러다. 같은 `undo` 줄을 그대로 두어
그 거부를 검증한다.

기대: `tangdown encode test/bad-undo-without-do.md` 는 0이 아닌
종료 코드로 실패하고(파서 단계 — `.geul`까지 가지 못한다), 메시지는
`case "can refund": a case only judges; do/run/undo statements are not allowed in a case (write do in a provides body)` 형태여야 한다.

## tangdown:Subject
- this document is `badundo` of `test`

## tangdown:See
- see `bank` from `bank/core`

## tangdown:Cases
- in case of `can refund`
  1. `account id` is required
  2. `balance sufficient` is a general rule using `bank`.`hasBalance`
  3. undo `bank`.`refund` when `balance sufficient`

## tangdown:Provides
- provides `refund`
  1. `account id` is required
