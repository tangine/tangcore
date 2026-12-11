# tango (C) — `check custom`

[English](README.md)

Go `tango check custom`의 C 이식판이다. 버전 0.10.0, MIT 라이선스(`../LICENSE`).
C 호스트 함수(rule, do)가 toulmin/c 함수 계약대로 쓰였는지 검사한다. 쓰임은
둘이다. tangostd/c를 검사하고, 사용자가 직접 쓴 custom 함수를 검사한다.

소스만 읽는다. 검사 대상을 전처리하거나 빌드하거나 실행하지 않는다.
libclang은 쓰지 않는다. 파서는 손으로 쓴 작은 C 읽개다(주석, 문자열,
`#include` 줄, 괄호를 읽고, 그다음 최상위 선언과 함수 정의를 읽는다). 아래
모양을 가리는 데 필요한 만큼만 읽는다.

## 설치

```sh
make            # build/tango를 만든다. toulmin/c는 ../../toulmin/c를 쓴다
make test       # build/test_tango를 만들어 돌린다(이 폴더에서 돌린다)
```

C11 컴파일러와 toulmin/c(`libtoulmin.a`, 없으면 `make`가 만든다)가 필요하다.
다른 toulmin/c는 `make TOULMIN=경로`로 준다.

## 사용

```sh
build/tango check custom [PATH]   # PATH를 빼면 "."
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
| 3 | 내부 오류(tango 버그, 또는 메모리 부족). |

### std인가 custom인가

플래그로 정하지 않는다. PATH나 그 위에서 가장 가까운, pkg-config 틀
(`*.pc.in`)이 있는 폴더가 정한다. 그 `Name:`이 `tangostd`이면(tangostd/c의
`tangostd.pc.in`) **std**다. 틀이 아예 없는 경우를 포함해 나머지는 모두
**custom**이다.

std 코드에서는 패키지의 공개 헤더 `include/tangostd/<패키지>.h`(틀 옆)가
그 패키지에 속하고, `<tangostd/X.h>`와 `"../X/…"`는 같은 실행에서 읽은
패키지 X를 가리킨다.

## 규칙

모든 코드는 코드의 유일한 원천인 `../go/pkg/custom/codes.yaml`에서 온다.
`tests/test_tango.c`가 여기서 내는 코드가 모두 그곳의 살아 있는 코드인지,
살아 있는 코드가 내는 코드와 내지 않는다고 적은 코드로 빠짐없이 나뉘는지,
내는 코드마다 시험 사례가 있는지 확인한다.

| 코드 | 수준 | C에서 검사하는 것 | 대상 |
|---|---|---|---|
| TSP-001 | check | 폴더나 `.c`/`.h` 파일을 읽을 수 없다. 나머지는 계속 읽는다. | 둘 다 |
| TSP-002 | check | 파일을 C 토큰으로 읽을 수 없다: 닫히지 않은 주석·문자열·문자 상수, 짝이 맞지 않는 괄호 `()[]{}`. 그 파일은 더 기여하지 않는다. | 둘 다 |
| TSV-006 | check | 한 패키지에서 함수나 변수가 두 번 정의됐다: 한 파일 안에서 두 번, 또는 두 파일에서 `static` 아니게. 패키지의 두 번째 비`static` `toulmin_registry`도 보고한다. | 둘 다 |
| TSV-007 | check | 패키지의 `toulmin_registry`를 정적으로 읽을 수 없다. 같은 파일에서 초기값과 함께 정의한 `toulmin_func_entry` 배열에 대해 `{entries, sizeof entries / sizeof entries[0]}`(또는 `{NULL, 0}`)이어야 하고, 항목은 모두 이름과 usage가 문자열 상수인 `{"Name", rule, do_fn, "usage"}`(지정 필드 허용)여야 한다. 이름을 읽을 수 없는 항목은 보고하고 TSV-008/009에서 건너뛴다. | 둘 다 |
| TSV-008 | check | 항목이 자기 패키지의 rule이나 do 함수가 아니다: `rule`과 `do_fn`이 둘 다 없거나 둘 다 있음, 함수 이름이 아닌 슬롯, 항목 이름의 snake_case가 아니고 `_`+그것으로 끝나지도 않는 이름(`"IsPaid"` → `is_paid`, `tangostd_approve_is_paid`), 패키지에 정의되지 않은 함수, `static` 함수, `rule`에 든 do나 `do_fn`에 든 rule, 옛 bool rule(`bool *out_activated`), 그 밖의 시그니처. | 둘 다 |
| TSV-009 | check | usage를 toulmin/c `toulmin_parse_usage`가 거부한다. `out:`이 있는 rule도 보고한다. | 둘 다 |
| TSV-010 | check | rule이나 do 시그니처인 비`static` 함수가 자기 패키지의 `toulmin_registry`에 등록되지 않았다. | 둘 다 |
| TSV-011 | check | custom 코드가 I/O를 한다: 데이터베이스, Redis, 네트워크(소켓, `netdb.h`, libcurl, gRPC, AWS), 프로세스(`spawn.h`, `sys/wait.h`), 파일 순회(`dirent.h`, `ftw.h`, `fts.h`, `glob.h` 등) 헤더를 include하거나, 함수 본문에서 파일 함수(`fopen`, `open`, `stat`, `mkdir`, `unlink`, `rename` 등)나 프로세스 함수(`system`, `popen`, `fork`, `exec*`, `posix_spawn*`)를 부른다. | custom |
| TSV-012 | check | tangostd 코드가 SQL 클라이언트 헤더를 include한다(tangostd/c `tests/nodb/test_nodb.c`의 목록: `libpq-fe.h`, `sqlite3.h`, `mysql.h`, `sql.h`, `sqlext.h`, 그리고 `libpq/`, `postgresql/`, `mysql/`, `mariadb/`). 같은 실행에서 읽은 패키지를 거쳐 그것에 닿는 include도 보고하고, include 사슬을 메시지에 적는다. | std |
| TSV-013 | check | tangostd `interface.yaml`이 데이터베이스 계약을 선언한다. Go와 같은 표지를 쓴다: `query:` 포트, `canonical_ddl`/`canonical_queries`, DDL, SQL 문, `postgres`. | std |

rule은 `toulmin_status f(toulmin_context *, toulmin_spec *const *, size_t,
void *, double *out_verdict, void **out_evidence)`, do는 `toulmin_error
*f(toulmin_context *, toulmin_spec *const *, size_t, void *)`이다.
`toulmin/toulmin.h`의 `toulmin_verdict_func`와 `toulmin_do_func`다. 매개변수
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
  `toulmin_registry`다(Go: `var Funcs`).
- TSP-002는 토큰과 괄호 오류만, 파일마다 하나 보고한다.
- TSV-006은 함수와 변수만 비교한다. 타입과 매크로는 비교하지 않는다.
- C에는 표준 "생성된 파일" 표시가 없어 TSV-011에 생성 파일 면제가 없다.
- std/custom은 `go.mod` 대신 `*.pc.in`으로 가린다.
