# 주문 처리 사가 (재고 → 결제 → 배송)

재고를 차감하고, 결제를 받고, 배송을 예약한다. 세 단계가 `run` 캐스케이드로
연결된 하나의 최상위 Run 패스이므로 보상 스택도 하나를 공유한다 — 배송
예약 단계에서 실패하면 이미 발화한 결제·재고 차감이 **발화 역순(LIFO)**
으로 보상된다: 배송 실패 → (결제 없음, 배송 단계는 undo 없음이므로 스킵)
→ 결제 환불 → 재고 복원. 결제 단계에서 실패하면 재고만 복원된다.

검증 포인트: 3단계 이상의 사가 체인, `undo`가 같은 case 안에서 선행하는
`do`를 요구하는 파서 검증(§undo), `tangdown effects`가 캐스케이드 전체의
`do`/`undo`를 문서 선언 순서로 열거하는지.

## tangdown:Subject
- this document is `order` of `test`

## tangdown:See
- see `inventory` from `shop/inventory`
- see `payment` from `shop/payment`
- see `shipping` from `shop/shipping`
- see `log` from `tangdown/log`

## tangdown:Cases
- in case of `can reserve inventory`
  1. `sku` is required
  2. `quantity` is required
  3. `stock available` is a general rule using `inventory`.`hasStock`
  4. `sku discontinued` is an except rule using `inventory`.`isDiscontinued`
  5. don't `stock available` when `sku discontinued`

- in case of `can charge payment`
  1. `customer id` is required
  2. `amount` is required
  3. `payment method valid` is a general rule using `payment`.`isValidMethod`
  4. `card blocked` is a counter rule using `payment`.`isCardBlocked`
  5. don't `payment method valid` when `card blocked`

- in case of `can book shipment`
  1. `shipping address` is required
  2. `address deliverable` is a general rule using `shipping`.`isDeliverable`

## tangdown:Provides
- provides `place order`
  1. `sku` is required
  2. `quantity` is required
  3. `customer id` is required
  4. `amount` is required
  5. `shipping address` is required
  6. do `inventory`.`reserve` once when `can reserve inventory`
  7. do `payment`.`charge` once when `can charge payment`
  8. do `shipping`.`bookSlot` once when `can book shipment`
  9. do `log`.`OrderComplete` when `can book shipment`
