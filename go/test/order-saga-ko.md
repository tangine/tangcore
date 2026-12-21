# 주문 처리 사가 (재고 → 결제 → 배송) — 한국어판

`test/order-saga.md`의 한국어 감사 표면판이다. 도메인 식별자(`inventory`,
`payment`, `shipping`, `log`와 case 이름)는 영어 코드베이스를 그대로 가리키고,
문장만 서술어형 정규형으로 옮겼다 — 같은 AST로 흡수되어 effects/gen 산출이
영어판과 동일하다. 재고를 차감하고, 결제를 받고, 배송을 예약하는 세 단계가
`진행한다` 캐스케이드로 연결된 하나의 최상위 Run 패스이므로 보상 스택도 하나를
공유한다: 배송 예약이 실패하면 이미 발화한 결제·재고 차감이 발화 역순(LIFO)으로
보상된다.

## tangdown:주제
- 이 문서는 `test` 의 `order` 이다

## tangdown:참조
- `inventory` 는 `shop/inventory` 에서 참조한다
- `payment` 는 `shop/payment` 에서 참조한다
- `shipping` 는 `shop/shipping` 에서 참조한다
- `log` 는 `tangdown/log` 에서 참조한다

## tangdown:사안
- `can reserve inventory` 의 경우에
  1. `sku` 는 필수다
  2. `quantity` 는 필수다
  3. `stock available` 은 `inventory`.`hasStock` 쓰는 일반 규칙이다
  4. `sku discontinued` 는 `inventory`.`isDiscontinued` 쓰는 예외 규칙이다
  5. `sku discontinued` 이면 `stock available` 무효다

- `can charge payment` 의 경우에
  1. `customer id` 는 필수다
  2. `amount` 는 필수다
  3. `payment method valid` 는 `payment`.`isValidMethod` 쓰는 일반 규칙이다
  4. `card blocked` 는 `payment`.`isCardBlocked` 쓰는 반박 규칙이다
  5. `card blocked` 이면 `payment method valid` 무효다

- `can book shipment` 의 경우에
  1. `shipping address` 는 필수다
  2. `address deliverable` 는 `shipping`.`isDeliverable` 쓰는 일반 규칙이다

## tangdown:업무
- `place order` 를 한다면
  1. `sku` 는 필수다
  2. `quantity` 는 필수다
  3. `customer id` 는 필수다
  4. `amount` 는 필수다
  5. `shipping address` 는 필수다
  6. `can reserve inventory` 면 한 번만 `inventory`.`reserve` 한다
  7. `can charge payment` 면 한 번만 `payment`.`charge` 한다
  8. `can book shipment` 면 한 번만 `shipping`.`bookSlot` 한다
  9. `can book shipment` 면 `log`.`OrderComplete` 한다
