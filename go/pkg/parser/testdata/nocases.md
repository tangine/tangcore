## tangdown:Subject
- this document is `heartbeat` of `testdata`

## tangdown:See
- see `audit` from `audit`

## tangdown:Provides
- provides `ping`
  1. `id` is required
  2. do `audit`.`Log` with {id: ctx["id"]}

## tangdown:Internal
- on start
  1. do `audit`.`Log` once
- every 1m
  1. do `audit`.`Log` once
