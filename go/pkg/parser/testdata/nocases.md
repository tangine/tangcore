## tango:Subject
- this document is `heartbeat` of `testdata`

## tango:See
- see `audit` from `example.com/audit`

## tango:Provides
- provides `ping`
  1. `id` is required
  2. do `audit`.`Log` with {id: ctx["id"]}

## tango:Internal
- on start
  1. do `audit`.`Log` once
- every 1m
  1. do `audit`.`Log` once
