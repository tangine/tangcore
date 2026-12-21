# do 이름 인자·출력

do 문장은 이름 인자(맥락 참조, JSON 리터럴, 중첩 객체·배열)와 출력 블록(하나 이상의
`이름: 맥락 참조`)을 싣는다. 맥락 참조는 값이 아니라 host 함수가 실행 때 ctx에서
읽거나 쓸 곳의 주소다.

## tangdown:주제
- 이 문서는 `testdata` 의 `ledger` 이다

## tangdown:참조
- `calc` 는 `app/calc` 에서 참조한다
- `log` 는 `app/log` 에서 참조한다

## tangdown:사안
- `합계 가능` 의 경우에
  1. `list` 는 필수다
  2. `목록 있음` 은 `calc`.`hasList` 쓰는 일반 규칙이다
- `한도 초과` 의 경우에
  1. `금액` 은 필수다
  2. `초과` 는 `calc`.`overLimit` 쓰는 일반 규칙이다

## tangdown:업무
- `합계` 를 한다면
  1. `list` 는 필수다
  2. `합계 가능` 이면 한 번만 {list: 맥락["list"], key: "money"} 로 `calc`.`Sum` 해서 {total: 맥락["total"]} 에 쓴다
  3. `합계 가능` 이면 {금액: 맥락["주문"]["금액"], 한도: 100} 로 `calc`.`Check` 한다
  4. `합계 가능` 확신 75% 이상이면 `calc`.`Now` 해서 {지금: 맥락["시각"]["지금"]} 에 쓴다
  5. `합계 가능` 확신 75% 이상이면 한 번만 `log`.`Done` 한다
  6. `합계 가능` 이 아니면 {code: 403, message: "exam_close"} 로 `log`.`Deny` 한다
  7. `한도 초과` 가 아니면 한 번만 `log`.`Pass` 한다
  8. `calc`.`Begin` 한다
  9. 한 번만 {session-id: 맥락["me"]["sid"]} 로 `calc`.`FindByID` 해서 {token-hash: 맥락["sess"]} 에 쓴다
  10. {claims: {id: 맥락["user"]["id"], email: 맥락["user"]["email"], sid: 맥락["user-sessions"]["id"]}, scopes: ["read", 맥락["scope"]], items: [{sku: "A-1", qty: 2}, {sku: 맥락["item"]["sku"], qty: 1}], extra: {}, tags: []} 로 `calc`.`IssueToken` 해서 {token: 맥락["mt"], token-hash: 맥락["mt-hash"]} 에 쓴다
  11. `calc`.`NewOpaqueToken` 해서 {token: 맥락["auth"]["token"]} 에 쓴다
  12. {rate: -1.5e3, ratio: 0.5, neg: -1, on: true, off: false, none: null, note: "a}, \"b\" 로 A", list: [1.5, null, {ok: true}]} 로 `calc`.`Tune` 한다

## tangdown:내부
- 매 1분마다
  1. 한 번만 `log`.`Tick` 한다
  2. `한도 초과` 가 아니면 `log`.`Pass` 한다
