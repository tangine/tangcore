# 공장 라인 기동 캐스케이드

전원 투입 → 가압 → 승온 → 생산 시작까지 4단계(`run` 캐스케이드 3단 이상)로
표현한다. 진동 이상 감지는 별도 사안(`can flag anomaly`)으로 분리해 생산
시작 사안에서 `checking`으로만 참조한다.

검증 포인트: `tangdown effects factoryline.`start line`` 이 캐스케이드
전체(전원 → 가압 → 승온 → 생산)의 `do`만 문서 순서로 열거하고, `checking`
으로만 참조되는 `can flag anomaly`의 `AlertOps`는 **포함하지 않아야** 한다
— `checking`은 Evaluate로 컴파일되어 순수하기 때문이다. 대비되는 두 번째
엔드포인트 `diagnostics`는 `can flag anomaly`를 `check`로 직접 노출하는데,
`check` 엔드포인트의 effect summary는 스펙상 항상 공집합이어야 한다(설령
그 case 자신이 `do`를 갖고 있어도).

## tangdown:Subject
- this document is `factoryline` of `test`

## tangdown:See
- see `plc` from `factory/plc`
- see `sensor` from `factory/sensor`
- see `log` from `tangdown/log`

## tangdown:Cases
- in case of `can flag anomaly`
  1. `line id` is required
  2. `vibration abnormal` is a general rule using `sensor`.`isVibrationAbnormal`

- in case of `can power on`
  1. `line id` is required
  2. `breaker closed` is a general rule using `plc`.`isBreakerClosed`

- in case of `can pressurize`
  1. `pressure in range` is a general rule using `sensor`.`isPressureInRange`

- in case of `can heat`
  1. `temperature in range` is a general rule using `sensor`.`isTemperatureInRange`

- in case of `can start production`
  1. `anomaly detected` is a general rule checking `can flag anomaly`
  2. `ready to produce` is a general rule using `plc`.`isReadyToProduce`
  3. don't `ready to produce` when `anomaly detected`

## tangdown:Provides
- provides `start line`
  1. `line id` is required
  2. do `plc`.`energize` once when `can power on`
  3. do `plc`.`openValve` once when `can pressurize`
  4. do `plc`.`enableHeater` once when `can heat`
  5. do `plc`.`startLine` once when `can start production`
  6. do `log`.`ProductionStarted` when `can start production`
- provides `diagnostics`
  1. `line id` is required
