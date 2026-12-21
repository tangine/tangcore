# Locale pairing test document

## tangdown:Subject
- this document is `대응` of `testdata`

## tangdown:See
- see `정책` from `app/policy`
- see `expression` from `tangstd/expression`
- see `관리자` from `admin`

## tangdown:Definitions
- `신용 기준` means 650 as `정책`.`Threshold`
- `차단 목록` means ["203.0.113.7", "198.51.100.9"]
- `파일 목록` reads `JSON list` from "./blocked.json"
- `신청인` means
  - has `연소득` as Currency
  - has `신용점수` as Integer

## tangdown:Rules
- `신용 충분` uses `expression`.`IsAtLeast` with {value: ctx["신용점수"], target: 650}
- `IP 차단` uses `정책`.`IsIPBlocked` with `차단 목록` and {ip: ctx["request"]["ip"]}
- `소스에 없음` uses `정책`.`Lacks` with `차단 목록` grounded on `source-body`
- `내부 IP` uses `정책`.`IsInternal`
- `우선 1` uses `정책`.`P1`
- `우선 2` uses `정책`.`P2`
- `우선 3` uses `정책`.`P3`

## tangdown:Cases
- in case of `접근 가능`
  1. `사용자` is required as Text
  2. `신용 충분` is a general rule
  3. `IP 차단` is a counter rule, level fail
  4. `내부 IP` is an except rule qualified 0.8, level review
  5. don't `신용 충분` when `IP 차단`
  6. `내부 IP` attacks `IP 차단` with force 0.5
  7. `내부 IP` supersedes `소스에 없음`
  8. `소스에 없음` is a counter rule
  9. don't `신용 충분` when `소스에 없음`
- in case of `관리 가능`
  1. `접근` is a general rule checking `접근 가능`
  2. `관리자 판정` is a general rule checking `관리자`.`관리 가능`
  3. `규정` is a counter rule checking `접근 가능` with `차단 목록` grounded on `source-body`
  4. don't `접근` when `규정`
  5. don't `관리자 판정` when `접근`
- in case of `순서 판정`
  1. `우선 1` is a general rule
  2. `우선 2` is a general rule
  3. `우선 3` is a general rule
  4. supersede in order: `우선 1` > `우선 2` > `우선 3`
  5. don't `우선 1` when `우선 2`
  6. don't `우선 1` when `우선 3`

## tangdown:Provides
- provides `접근`
  1. `사용자` is required
  2. do `정책`.`Load` into {user: ctx["user"], hash: ctx["hash"]}
  3. do `정책`.`Grant` once with {id: ctx["user"]["id"], tags: ["a", 1, true, null], meta: {k: ctx["m"]}} when `접근 가능`
  4. do `정책`.`Audit` when `접근 가능` if at least 75% certain
  5. do `정책`.`Deny` with {code: 403} unless `접근 가능`
  6. do `정책`.`Elevate` when `관리자`.`관리 가능`
  7. do `정책`.`Drop` unless `관리자`.`관리 가능`

## tangdown:Internal
- on start
  1. do `정책`.`Boot` once
- on `정책`.`buttonPress`
  1. do `정책`.`Press` once when `접근 가능`
- on `접근`.complete
  1. do `정책`.`After` once
- every 30s
  1. do `정책`.`Tick` once when `관리자`.`관리 가능` if above 60% certain
- every 1s until `순서 판정`
  1. do `정책`.`Serve` once
