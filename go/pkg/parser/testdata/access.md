## tangdown:Subject
- this document is `api` of `testdata`

## tangdown:See
- see `policy` from `bank/policy`
- see `log` from `tangdown/log`

## tangdown:Cases
- in case of `can access`
  1. `user` is required
  2. `authenticate` is a general rule
  3. `block ip` is a counter rule using `policy`.`IsIPBlocked` with `blocklist`
  4. `exempt internal ip` is an except rule using `policy`.`IsInternalIP`
  5. don't `authenticate` when `block ip`
  6. don't `block ip` when `exempt internal ip`

## tangdown:Provides
- provides `access`
  1. `user` is required
  2. do `policy`.`Allow` when `can access`
  3. do `log`.`AccessResult` when `can access`
  4. do `policy`.`Deny` unless `can access`
