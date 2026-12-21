## tangdown:Subject
- this document is `reins` of `testdata`

## tangdown:See
- see `policy` from `bank/policy`

## tangdown:Cases
- in case of `can pass`
  1. `has license` is a general rule using `policy`.`HasLicense`
  2. `overdrawn` is a counter rule using `policy`.`IsOverdrawn`, level fail
  3. `pending` is a counter rule using `policy`.`IsPending`, level review
  4. `overdrawn` supersedes `pending`
  5. don't `has license` when `pending`
  6. don't `has license` when `overdrawn`
