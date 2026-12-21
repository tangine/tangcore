## tangdown:Subject
- this document is `comail` of `testdata`

## tangdown:See
- see `check` from `mail/check`

## tangdown:Cases
- in case of `can accept`
  1. `spf ok` is a general rule using `check`.`SpfPass` grounded on `source-body`
  2. `source lacks email` is a counter rule using `check`.`SourceLacksEmail` grounded on `source-body` and `mx`, level fail
  3. don't `spf ok` when `source lacks email`
