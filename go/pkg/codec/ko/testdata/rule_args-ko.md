# 규칙 인자

호스트 규칙은 기준절 자리에 `{…}` 블록을 써서 맥락 참조와 상수를 이름 인자로
받는다. 정의 용어와 함께 쓰면 그리고로 잇는다.

## tangdown:주제
- 이 문서는 `testdata` 의 `login` 이다

## tangdown:참조
- `auth` 는 `app/auth` 에서 참조한다
- `정책` 은 `app/policy` 에서 참조한다

## tangdown:정의
- `차단 목록` 은 ["10.0.0.1","10.0.0.2"] 을 뜻한다
- `잠금 기준` 은 5 를 뜻한다

## tangdown:규칙
- `비밀번호 맞음` 은 {password-hash: 맥락["user"]["password-hash"], password: 맥락["request"]["password"]} 을 기준으로 하는 `auth`.`VerifyPassword` 쓰는 규칙이다
- `IP 차단` 은 `차단 목록` 그리고 {ip: 맥락["request"]["ip"], ports: [80, 443], opts: {mode: "strict", ratio: -0.25, strict: true, note: null}} 을 기준으로 하는 `정책`.`IsIPBlocked` 쓰는 규칙이다

## tangdown:사안
- `로그인 가능` 의 경우에
  1. `비밀번호 맞음` 은 일반 규칙이다
  2. `IP 차단` 은 반박 규칙이다
  3. `IP 차단` 이면 `비밀번호 맞음` 무효다
  4. `잠김` 은 `잠금 기준` 그리고 {user: 맥락["user"]["id"]} 을 기준으로 하는 `auth`.`IsLocked` 쓰는 반박 규칙이다
  5. `잠김` 이면 `비밀번호 맞음` 무효다
