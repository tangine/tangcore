# tangdown (C) — `gen`, `check custom`

[한국어 문서](README.ko.md)

Go `tangdown check custom`의 C 이식판이다. 버전 0.10.0, MIT 라이선스(`../LICENSE`).
C 호스트 함수(rule, do)가 tangine/c 함수 계약대로 쓰였는지 검사한다. 쓰임은
둘이다. tangstd/c를 검사하고, 사용자가 직접 쓴 custom 함수를 검사한다.

소스만 읽는다. 검사 대상을 전처리하거나 빌드하거나 실행하지 않는다.
libclang은 쓰지 않는다. 파서는 손으로 쓴 작은 C 읽개다(주석, 문자열,
`#include` 줄, 괄호를 읽고, 그다음 최상위 선언과 함수 정의를 읽는다). 아래
모양을 가리는 데 필요한 만큼만 읽는다.

## C 생성

`build/tangdown gen PATH -t c -o OUT`에서 대상 언어 기본값은 C다. PATH는 마크다운 파일 또는 같은 폴더의 `*.tangdown.md` 문서 묶음이다. OUT이 폴더면 `tangdown_gen.c`를 쓰고, `.c` 경로면 해당 파일을 쓴다. 생략하면 표준 출력에 쓴다. Go 도구 없이 실행한다. 생성한 C 파일은 참조하는 tangstd 패키지와 tangine에 링크한다. 호출 예시는 `tests/gen/run.c`에 있다.

- `tangdown_checking(name, ctx, host, &verdict)`는 사안의 유일한 결론의 판정값을 `verdict`에 쓴다. 다른 사안의 연속 판정값을 All과 Any에서도 그대로 쓴다.
- `tangdown_provide(name, ctx, host)`는 업무를 순서대로 실행한다. 중첩 반복의 각 원소는 쓰기 영역과 사안 캐시를 따로 갖는다. 한 번만 실행하는 단계는 성공했을 때만 루트 맥락에 위치별로 기록한다.
- `tangdown_internal(kind, name, ctx, host, &done)`은 이벤트(`on`) 또는 틱(`every`) 한 번을 처리한다. 주기 호출은 호스트가 담당한다. 각 틱 시작 전에 종료 사안을 판정하고 성립하면 done을 켠다.
- 맥락에 `tangine_value_release` 소멸자를 등록한다. host는 사용자 함수 레지스트리이며 별칭이 붙은 함수 이름은 `별칭.함수명`이다. user_data는 키와 태그가 일치하는 포인터로 주입한다. 예를 들어 `ctx->set(ctx, "tangstd/mail", tangine_value_ptr("tangstd/mail", &transport, NULL))`이다. 사용자 함수는 `host/함수명`을 쓴다. 규칙의 근거는 소유권을 넘기는 `tangine_value`이며 반환 오류는 `tangine_error_free`로 해제한다.

사안을 성공적으로 평가하면 인자 블록에서 `판정["사안명"]`으로 결과를 읽는다. `["verdict"]`와 `["results"]` 필드는 점 표기법으로도 읽을 수 있다. 정식 경로는 `맥락["judgments"]["사안명"]`이다. 읽기 전용이며 조회는 재평가를 일으키지 않는다. 반복마다 기록은 해당 원소의 맥락에만 남는다.

한국어·영어 규칙, 사안, 업무와 이름 붙인 입력·출력 블록을 지원한다. 정의는 JSON 문자열 목록과 문서 상대 경로의 JSON 목록 파일을 지원한다. 목록은 생성할 때 읽어 내장하며 기준절에 이름과 인자 블록을 함께 쓸 수 있다. 생성자형 정의, 보고 수준·근거 메타데이터, 타입이 붙은 필수 입력, 다른 패키지 사안 참조는 지원하지 않는다. 호스트 함수는 실행 시 찾는다. 생성된 패키지들은 같은 진입점 이름을 쓰므로 별도로 링크한다.

## 설치

```sh
make            # builds build/tangdown; tangine/c is taken from ../../tangine/c
make test       # builds and runs build/test_tangdown (run from this folder)
```

C11 컴파일러와 tangine/c(`libtangine.a`, 없으면 `make`가 만든다)가 필요하다.
다른 tangine/c는 `make TANGINE=경로`로 준다.

## 사용

```sh
build/tangdown check custom [PATH]   # PATH defaults to "."
```

PATH는 폴더다. 그 아래에서 `.c` 파일이 있는 폴더 하나가 패키지 하나이고,
그 폴더의 `.c`·`.h` 파일이 패키지 파일이다. `test_*.c`·`test_*.h` 파일,
`testdata` 폴더, `.md` 파일, 숨은 항목은 건너뛴다.

진단은 하나에 한 줄씩 stdout에 찍는다. 파일, 줄, 열, 코드, 메시지 순으로
정렬하고, 맨 끝에 개수 줄을 찍는다.

```
file:line:col: CODE [level]: message
check N, lint M
```

줄과 열은 1부터 세고, 열은 바이트로 센다. 읽지 못한 파일은 `0:0`에 보고한다.
종료 코드는 Go와 같다.

| 종료 | 언제 |
|---|---|
| 0 | check 진단이 없다. lint만 있어도 0이다. |
| 1 | check 진단이 있거나, PATH가 없거나 폴더가 아니다. stderr에 `PATH: N check diagnostics`, `PATH: not a folder`, `stat PATH: …` 중 하나가 찍힌다. |
| 2 | 사용법 잘못: PATH가 둘 이상, 모르는 플래그, 모르는 명령. stderr에 `Error: …`와 사용법이 찍힌다. |
| 3 | 내부 오류(tangdown 버그, 또는 메모리 부족). |

### std인가 custom인가

플래그로 정하지 않는다. PATH나 그 위에서 가장 가까운, pkg-config 틀
(`*.pc.in`)이 있는 폴더가 정한다. 그 `Name:`이 `tangstd`이면(tangstd/c의
`tangstd.pc.in`) **std**다. 틀이 아예 없는 경우를 포함해 나머지는 모두
**custom**이다.

std 코드에서는 패키지의 공개 헤더 `include/tangstd/<패키지>.h`(틀 옆)가
그 패키지에 속하고, `<tangstd/X.h>`와 `"../X/…"`는 같은 실행에서 읽은
패키지 X를 가리킨다.

## 규칙

모든 코드는 코드의 유일한 원천인 `../go/pkg/custom/codes.yaml`에서 온다.
`tests/test_tangdown.c`가 여기서 내는 코드가 모두 그곳의 살아 있는 코드인지,
살아 있는 코드가 내는 코드와 내지 않는다고 적은 코드로 빠짐없이 나뉘는지,
내는 코드마다 시험 사례가 있는지 확인한다.

| 코드 | 수준 | C에서 검사하는 것 | 대상 |
|---|---|---|---|
| TSP-001 | check | 폴더나 `.c`/`.h` 파일을 읽을 수 없다. 나머지는 계속 읽는다. | 둘 다 |
| TSP-002 | check | 파일을 C 토큰으로 읽을 수 없다: 닫히지 않은 주석·문자열·문자 상수, 짝이 맞지 않는 괄호 `()[]{}`. 그 파일은 더 기여하지 않는다. | 둘 다 |
| TSV-006 | check | 한 패키지에서 함수나 변수가 두 번 정의됐다: 한 파일 안에서 두 번, 또는 두 파일에서 `static` 아니게. 패키지의 두 번째 비`static` `tangine_registry`도 보고한다. | 둘 다 |
| TSV-007 | check | 패키지의 `tangine_registry`를 정적으로 읽을 수 없다. 같은 파일에서 초기값과 함께 정의한 `tangine_func_entry` 배열에 대해 `{entries, sizeof entries / sizeof entries[0]}`(또는 `{NULL, 0}`)이어야 하고, 항목은 모두 이름과 usage가 문자열 상수인 `{"Name", rule, do_fn, "usage"}`(지정 필드 허용)여야 한다. 이름을 읽을 수 없는 항목은 보고하고 TSV-008/009에서 건너뛴다. | 둘 다 |
| TSV-008 | check | 항목이 자기 패키지의 rule이나 do 함수가 아니다: `rule`과 `do_fn`이 둘 다 없거나 둘 다 있음, 함수 이름이 아닌 슬롯, 항목 이름의 snake_case가 아니고 `_`+그것으로 끝나지도 않는 이름(`"IsPaid"` → `is_paid`, `tangstd_approve_is_paid`), 패키지에 정의되지 않은 함수, `static` 함수, `rule`에 든 do나 `do_fn`에 든 rule, 옛 bool rule(`bool *out_activated`), 그 밖의 시그니처. | 둘 다 |
| TSV-009 | check | usage를 tangine/c `tangine_parse_usage`가 거부한다. `out:`이 있는 rule도 보고한다. | 둘 다 |
| TSV-010 | check | rule이나 do 시그니처인 비`static` 함수가 자기 패키지의 `tangine_registry`에 등록되지 않았다. | 둘 다 |
| TSV-011 | check | custom 코드가 I/O를 한다: 데이터베이스, Redis, 네트워크(소켓, `netdb.h`, libcurl, gRPC, AWS), 프로세스(`spawn.h`, `sys/wait.h`), 파일 순회(`dirent.h`, `ftw.h`, `fts.h`, `glob.h` 등) 헤더를 include하거나, 함수 본문에서 파일 함수(`fopen`, `open`, `stat`, `mkdir`, `unlink`, `rename` 등)나 프로세스 함수(`system`, `popen`, `fork`, `exec*`, `posix_spawn*`)를 부른다. | custom |
| TSV-012 | check | tangstd 코드가 SQL 클라이언트 헤더를 include한다(tangstd/c `tests/nodb/test_nodb.c`의 목록: `libpq-fe.h`, `sqlite3.h`, `mysql.h`, `sql.h`, `sqlext.h`, 그리고 `libpq/`, `postgresql/`, `mysql/`, `mariadb/`). 같은 실행에서 읽은 패키지를 거쳐 그것에 닿는 include도 보고하고, include 사슬을 메시지에 적는다. | std |
| TSV-013 | check | tangstd `interface.yaml`이 데이터베이스 계약을 선언한다. Go와 같은 표지를 쓴다: `query:` 포트, `canonical_ddl`/`canonical_queries`, DDL, SQL 문, `postgres`. | std |

rule은 `tangine_status f(tangine_context *, tangine_spec *const *, size_t,
void *, double *out_verdict, void **out_evidence)`, do는 `tangine_error
*f(tangine_context *, tangine_spec *const *, size_t, void *)`이다.
`tangine/tangine.h`의 `tangine_verdict_func`와 `tangine_do_func`다. 매개변수
이름은 자유다.

다음 코드는 내지 않는다.

| 코드 | 까닭 |
|---|---|
| TSP-003, TSP-004, TSV-002 | specs 폴더 배치는 이 이식판의 범위가 아니다. |
| TSP-005 | C에는 Go처럼 `_` 이름을 무시하는 것이 없다. |
| TSP-006 | C에는 import 경로가 없어 폴더 이름이 틀릴 일이 없다. |
| TSV-001 | C에는 package 절이 없다. |
| TSV-003 | C에는 `package main`이 없다. |
| TSV-004, TSV-005 | codes.yaml에서 폐기됐다. |

## Go와 다른 점

- 파서는 컴파일러 앞단이 아니라 손으로 쓴 읽개다. 전처리기를 돌리지
  않는다. `#if` 갈래는 모두 읽고 매크로는 펼치지 않으므로, 매크로로 쓴
  함수는 보이지 않는다.
- 패키지는 `.c` 파일이 있는 폴더이고, 등록부는 패키지의 비`static`
  `tangine_registry`다(Go: `var Funcs`).
- TSP-002는 토큰과 괄호 오류만, 파일마다 하나 보고한다.
- TSV-006은 함수와 변수만 비교한다. 타입과 매크로는 비교하지 않는다.
- C에는 표준 "생성된 파일" 표시가 없어 TSV-011에 생성 파일 면제가 없다.
- std/custom은 `go.mod` 대신 `*.pc.in`으로 가린다.

## 사안 속성

사안 머리 아래 번호 목록 전에 속성을 각각 한 번씩 순서와 무관하게 선언한다. 기본은 비순환이며 알파와 지수는 각각 양의 십진수로 기본값은 1이다. 모든 규칙은 공격 간선을 따라 유일한 일반 결론에 도달해야 한다. 예외가 포함된 순환과 출구 없는 순환은 거부한다.

- `- 순환 가능하다.`
- `- 알파는 1.5이다.`
- `- 지수는 2이다.`

사안의 번호 목록 앞에 `- 알파는 맥락["조정"]["알파"] 이다.`, `- 지수는 맥락["지수"] 이다.`처럼 쓸 수 있다. 각 속성은 상수와 맥락 참조 중 하나로 한 번만 선언한다. 생략하면 1이다. 앞 사안의 판정을 활용하려면 업무에서 판정을 유한한 양수로 변환해 맥락에 저장한다. 평가를 시작할 때 값을 읽고 순환 중에는 고정한다. 참조한 값이 없거나 유한한 양수가 아니면 평가 오류다.
