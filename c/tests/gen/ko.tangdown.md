## tangdown:주제
- 이 문서는 `demo` 의 `검사` 이다
## tangdown:정의
- `목록` 은 ["red","blue","red"] 을 뜻한다
## tangdown:규칙
- `등록` 은 `목록` 그리고 {value: "red"} 을 기준으로 하는 `contains` 쓰는 규칙이다
## tangdown:사안
- `등록 여부` 의 경우에
  1. `등록` 은 일반 규칙이다
- `정상` 의 경우에
  1. `판단` 은 맥락["items"] 의 모든 `item` 이 `good` 판정 쓰는 일반 규칙이다
- `전진` 의 경우에
  - 지수는 맥락["power"] 이다.
  - 순환 가능하다.
  - 알파는 맥락["tune"]["alpha"] 이다.
  1. `free` 는 {value: 1.0} 을 기준으로 하는 `score` 쓰는 일반 규칙이다
  2. `block` 은 {value: 0.8} 을 기준으로 하는 `score` 쓰는 반박 규칙이다
  3. `noise` 는 {value: 0.4} 을 기준으로 하는 `score` 쓰는 반박 규칙이다
  4. `block` 이면 `free` 무효다
  5. `noise` 이면 `block` 무효다
  6. `block` 이면 `noise` 무효다
## tangdown:업무
- `검사` 를 한다면
  1. 맥락["items"] 의 각 `item` 에 대하여
    1. `good` 면 {label: 1, value: 판정["good"]["verdict"]} 로 `record` 한다
- `보고` 를 한다면
  1. `등록 여부` 면 {record: 판정["등록 여부"], value: 판정["등록 여부"].verdict, rows: 판정["등록 여부"]["results"]} 로 `inspectJudgment` 한다
