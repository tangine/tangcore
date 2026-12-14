## tango:주제
- 이 문서는 `demo` 의 `검사` 이다
## tango:정의
- `목록` 은 ["red","blue","red"] 을 뜻한다
## tango:규칙
- `등록` 은 `목록` 그리고 {value: "red"} 을 기준으로 하는 `contains` 쓰는 규칙이다
## tango:사안
- `등록 여부` 의 경우에
  1. `등록` 은 일반 규칙이다
- `정상` 의 경우에
  1. `판단` 은 맥락["items"] 의 모든 `item` 이 `good` 판정 쓰는 일반 규칙이다
## tango:업무
- `검사` 를 한다면
  1. 맥락["items"] 의 각 `item` 에 대하여
    1. `good` 면 {label: 1, value: 판정["good"]["verdict"]} 로 `record` 한다
- `보고` 를 한다면
  1. `등록 여부` 면 {record: 판정["등록 여부"], value: 판정["등록 여부"].verdict, rows: 판정["등록 여부"]["results"]} 로 `inspectJudgment` 한다
