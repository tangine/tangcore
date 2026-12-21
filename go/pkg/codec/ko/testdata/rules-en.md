## tangdown:Subject
- this document is `대출심사` of `testdata`

## tangdown:See
- see `심사` from `app/loan`

## tangdown:Definitions
- `신용 기준` means 650 as `심사`.`Threshold`

## tangdown:Rules
- `신용 충분` uses `심사`.`creditOK` with `신용 기준`
- `우대 대상` uses `심사`.`isPreferred` grounded on `신청 원문`

## tangdown:Cases
- in case of `승인 가능`
  1. `신용 충분` is a general rule
- in case of `우대 가능`
  1. `우대 대상` is a general rule
