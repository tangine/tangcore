# Orders

## tango:Subject
- this document is `order` of `shop`

## tango:See
- see `adm` from `../admin`
- see `log` from `log`
- see `bank` from `bank`

## tango:Cases
- in case of `placed`
  1. `pay ok` is a general rule checking `paid`
- in case of `approval status`
  1. `approval` is a general rule checking `adm`.`approved`
- in case of `logged status`
  1. `logged` is a general rule checking `log`.`seen`

## tango:Provides
- provides `order`
  1. do `bank`.`Charge` when `paid`
