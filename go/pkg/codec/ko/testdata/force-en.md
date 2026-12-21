## tangdown:Subject
- this document is `공격세기` of `testdata`

## tangdown:See
- see `심사` from `app/loan`

## tangdown:Rules
- `신용 충분` uses `심사`.`creditOK`
- `신용 부족` uses `심사`.`creditLow`
- `연체 있음` uses `심사`.`hasArrears`
- `내부 직원` uses `심사`.`isStaff`

## tangdown:Cases
- in case of `승인 가능`
  1. `신용 충분` is a general rule
  2. `신용 부족` is a counter rule qualified 0.8
  3. `연체 있음` is a counter rule, level fail
  4. `내부 직원` is an except rule
  5. don't `신용 충분` when `신용 부족`
  6. `연체 있음` attacks `신용 충분` with force 0.5
  7. `내부 직원` attacks `연체 있음` with force 1
  8. `내부 직원` attacks `신용 부족` with force 0.25
