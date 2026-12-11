## tango:주제
- 이 문서는 `testdata` 의 `heartbeat` 이다

## tango:참조
- `audit` 은 `example.com/audit` 에서 참조한다

## tango:업무
- `ping` 을 한다면
  1. `id` 는 필수다
  2. {id: 맥락["id"]} 로 `audit`.`Log` 한다

## tango:내부
- `start` 발생 시
  1. 한 번만 `audit`.`Log` 한다
- 매 1분마다
  1. 한 번만 `audit`.`Log` 한다
