## tangdown:Subject
- this document is `계좌이체` of `testdata`

## tangdown:See
- see `은행` from `bank/core`
- see `기록` from `tangdown/log`

## tangdown:Cases
- in case of `출금 가능`
  1. `보내는 계좌` is required
  2. `금액` is required
  3. `잔액 충분` is a general rule using `은행`.`hasBalance`
  4. `계좌 동결` is a counter rule using `은행`.`isFrozen`
  5. don't `잔액 충분` when `계좌 동결`

- in case of `입금 가능`
  1. `받는 계좌` is required
  2. `수취 계좌 유효` is a general rule using `은행`.`isValidAccount`

## tangdown:Provides
- provides `이체`
  1. `보내는 계좌` is required
  2. `받는 계좌` is required
  3. `금액` is required
  4. do `은행`.`withdraw` once when `출금 가능`
  5. do `은행`.`deposit` once when `입금 가능`
  6. do `기록`.`TransferComplete` when `입금 가능`
