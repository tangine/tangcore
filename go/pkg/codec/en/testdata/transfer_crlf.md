# 계좌 이체

출금하고 입금한다. 입금이 실패하면 출금을 환불한다.
어느 시점에 실패해도 계좌 총합은 보존되거나, 사람의 검토로 올라간다.

## tangdown:Subject
- this document is `transfer` of `testdata`

## tangdown:See
- see `bank` from `bank/core`
- see `log` from `tangdown/log`

## tangdown:Cases
- in case of `can withdraw`
  1. `from account` is required
  2. `amount` is required
  3. `balance sufficient` is a general rule using `bank`.`hasBalance`
  4. `account frozen` is a counter rule using `bank`.`isFrozen`
  5. don't `balance sufficient` when `account frozen`

- in case of `can deposit`
  1. `to account` is required
  2. `recipient valid` is a general rule using `bank`.`isValidAccount`

## tangdown:Provides
- provides `transfer`
  1. `from account` is required
  2. `to account` is required
  3. `amount` is required
  4. do `bank`.`withdraw` once when `can withdraw`
  5. do `bank`.`deposit` once when `can deposit`
  6. do `log`.`TransferComplete` when `can deposit`
