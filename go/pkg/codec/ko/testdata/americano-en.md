## tangdown:Subject
- this document is `아메리카노` of `testdata`

## tangdown:See
- see `팔` from `robot/arm`
- see `센서` from `robot/sensor`

## tangdown:Definitions
- `서빙 온도` means 65°C as `센서`.`Temperature`

## tangdown:Cases
- in case of `컵 놓기 가능`
  1. `주문 접수` is a general rule using `센서`.`isOrdered`
  2. `컵 없음` is a counter rule using `센서`.`noCupAvailable`
  3. don't `주문 접수` when `컵 없음`

- in case of `물 붓기 가능`
  1. `컵 놓임` is a general rule using `센서`.`cupIsPlaced`

- in case of `추출 가능`
  1. `물 부어짐` is a general rule using `센서`.`waterIsPoured`

- in case of `서빙 가능`
  1. `추출 완료` is a general rule using `센서`.`isComplete`
  2. `저온` is an except rule using `센서`.`temperatureLow` with `서빙 온도`
  3. don't `추출 완료` when `저온`

## tangdown:Provides
- provides `커피 만들기`
  1. do `팔`.`placeCup` once when `컵 놓기 가능`
  2. do `팔`.`pourWater` once when `물 붓기 가능`
  3. do `팔`.`extractShot` once when `추출 가능`
  4. do `팔`.`serve` once when `서빙 가능`
  5. do `기록`.`CoffeeStatus` when `서빙 가능`

## tangdown:Internal
- every 1s until `서빙 가능`
  1. do `팔`.`placeCup` once when `컵 놓기 가능`
