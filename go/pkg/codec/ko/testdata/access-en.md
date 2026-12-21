## tangdown:Subject
- this document is `접근제어` of `testdata`

## tangdown:See
- see `정책` from `bank/policy`
- see `기록` from `tangdown/log`

## tangdown:Cases
- in case of `접근 가능`
  1. `사용자` is required
  2. `인증` is a general rule
  3. `IP 차단` is a counter rule using `정책`.`IsIPBlocked` with `차단 목록`
  4. `내부 IP 예외` is an except rule using `정책`.`IsInternalIP`
  5. don't `인증` when `IP 차단`
  6. don't `IP 차단` when `내부 IP 예외`

## tangdown:Provides
- provides `접근`
  1. `사용자` is required
  2. do `정책`.`Allow` when `접근 가능`
  3. do `기록`.`AccessResult` when `접근 가능`
  4. do `정책`.`Deny` unless `접근 가능`
