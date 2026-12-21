# 아메리카노 제조

고객이 주문하면 컵을 놓고, 물을 붓고, 추출하여 서빙한다. 센서 갱신이 늦으면
다음 틱이 이어받는다 — 팔 동작은 once로 틱 재실행에서 보호된다.

## tangdown:Subject
- this document is `americano` of `testdata`

## tangdown:See
- see `arm` from `robot/arm`
- see `sensor` from `robot/sensor`

## tangdown:Definitions
- `serve temperature` means 65°C as `sensor`.`Temperature`

## tangdown:Cases
- in case of `can place cup`
  1. `order received` is a general rule using `sensor`.`isOrdered`
  2. `no cup` is a counter rule using `sensor`.`noCupAvailable`
  3. don't `order received` when `no cup`

- in case of `can pour water`
  1. `cup placed` is a general rule using `sensor`.`cupIsPlaced`

- in case of `can brew espresso`
  1. `water poured` is a general rule using `sensor`.`waterIsPoured`

- in case of `can serve coffee`
  1. `brewing complete` is a general rule using `sensor`.`isComplete`
  2. `low temperature` is an except rule using `sensor`.`temperatureLow` with `serve temperature`
  3. don't `brewing complete` when `low temperature`

## tangdown:Provides
- provides `make coffee`
  1. do `arm`.`placeCup` once when `can place cup`
  2. do `arm`.`pourWater` once when `can pour water`
  3. do `arm`.`extractShot` once when `can brew espresso`
  4. do `arm`.`serve` once when `can serve coffee`
  5. do `log`.`CoffeeStatus` when `can serve coffee`

## tangdown:Internal
- every 1s until `can serve coffee`
  1. do `arm`.`placeCup` once when `can place cup`
