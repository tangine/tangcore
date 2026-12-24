# custom 규칙 목록 (설계 문서)

이 문서는 Go host 함수 코드(사용자 커스텀 함수 `specs/internal/**/*.go`와 tangstd 모듈) 단독 규칙의 설계 근거다. 진단 코드 목록(요약·설명·예·고치는 법)의 SSOT는 `codes.yaml`이고, 코드 상수 `codes_gen.go`는 거기서 `diagnostic.GenerateCodes`로 만든다(생성 명령은 없고, 시험이 생성물과 같은지 확인한다). 명령은 `tangdown check custom [PATH]`. 쓰는 법은 `GRAMMAR.md`. 교차 규칙은 마지막 절에 후보만 있고 구현하지 않았다.

## 무엇인가

TANGDOWN이 부르는 host 함수(rule, do — 패키지의 `var Funcs` 레지스트리에 등록한 것)와 그 보조 코드를 사용자가 Go로 직접 쓴 것이다. 10번 SSOT TS(tangstd·커스텀 함수, 2026-12-11 사용자 결정)이고, 선언이 아니라 Go 코드로 된 유일한 SSOT다: 담는 결정은 host 함수의 등록과 Usage 계약, 그리고 그 구현이다. 승인 잠금 대상은 아니다. yongol이 파싱해 단독 검사하고, 교차 검사가 쓸 모델(패키지·`Funcs` 항목·구조체 필드·import)을 만든다. 파싱은 Go 표준 AST(`go/parser`, `go/ast`, `go/token`)만 쓴다. `go/types`, `golang.org/x/tools/go/packages`, 빌드·실행은 쓰지 않는다. 그래서 타입은 원문 문자열이고, 같은 이름이 다른 것을 가리키는지(가려진 `error`, 별칭 타입)는 보지 않는다.

## 대상 (std·custom)

tangdown로 옮기며(2026-12-11 사용자 결정) yongol specs 밖의 Go 코드도 읽게 했다.

- **PATH.** `manifest.yaml`이 있는 폴더(yongol specs)는 그 아래 `internal/`을, 부모에 `manifest.yaml`이 있는 `internal` 폴더는 그 폴더를 읽고 아래 "배치" 규칙을 모두 쓴다(패키지 `Path`는 `internal/<경로>`). 그 밖의 폴더는 Go 패키지 하나이거나 패키지 트리이고, 루트 폴더도 패키지일 수 있다. specs 배치 규칙(TSP-003, TSP-004, TSV-002)은 쓰지 않고 `.go` 아닌 파일은 무시한다(go 모듈에는 `go.mod`, `README.md`, `interface.yaml` 같은 파일이 있기 마련이다). 패키지 `Path`는 모듈 안이면 import 경로(`<module>/<경로>`), 모듈 밖이면 상대 경로다.
- **std·custom.** `specs/internal` 배치는 항상 custom이다. 그 밖에서는 가장 가까운 `go.mod`가 표준 Go 모듈 또는 그 하위 모듈일 때 std를 적용한다. 플래그를 두지 않은 것은 같은 코드에 두 판정이 나오지 않게 하기 위해서다.
- **custom만:** TSV-011(I/O 금지), TSV-015~TSV-020(런타임 안전). tangstd는 tangdown 자신의 라이브러리이고 `MustGet` 같은 panic 함수를 일부러 둔다.
- **std만:** TSV-012(DB import), TSV-013(`interface.yaml` DB 계약). tangstd는 파일·세션·캐시를 맡으므로 I/O는 허용하지만, DB는 yongol model 몫이다(tangstd README "No Database Access"). 이 둘은 tangstd 루트 시험 `TestNoDBImport`·`TestNoDBContract`가 하던 검사다.
- 나머지 코드는 둘 다에 쓴다.

## 배치 (specs)

| 자리 | 처리 | 코드 | 근거 |
|---|---|---|---|
| `internal/<경로>/*.go` | 그 폴더 패키지의 파일 | — | 폴더 하나 = Go 패키지 하나(사용자 결정) |
| `internal/*.go` | 읽지 않음 | TSP-003 | 참조 경로 `internal/<경로>`가 없다. Models의 MOP-010과 같은 원칙 |
| `*_test.go` | 허용, 읽지 않음 | — | 아래 "시험 파일" |
| `testdata/` 폴더 | 무시 | — | go 도구가 무시하는 시험 자료 자리. `_test.go`를 허용하므로 짝으로 허용 |
| `.md`, 숨김(`.`로 시작) | 무시 | — | Models와 같다 |
| `.go`·`.md` 아닌 파일 | 읽지 않음 | TSP-004 | 조용히 무시하지 않는다. Models의 MOP-012와 같은 원칙 |
| `_`로 시작하는 파일·폴더 | 읽지 않음 | TSP-005 | go 도구가 건너뛰므로 `arts/backend/internal`에 복사된 뒤 빌드에서 말없이 빠진다 |
| import 경로 요소가 아닌 폴더 이름 | 읽지 않음 | TSP-006 | 폴더 경로가 import 경로이자 TANGDOWN 참조 경로다 |
| `.go`도 읽은 하위 폴더도 없는 폴더 | 진단 | TSV-002 | 패키지도 중간 폴더도 아니다. 하위 폴더만 있는 중간 폴더는 허용 |

- PATH는 `internal` 폴더 자체이거나 specs 폴더다. `manifest.yaml` 파일이 있는 폴더만 specs 폴더로 보고 그 아래 `internal/`을 읽는다(다른 추측 없음). specs 폴더에 `internal/`이 없으면 사용자 코드가 없는 것이라 진단하지 않는다(대부분의 프로젝트는 사용자 코드가 없다). `internal` 폴더를 직접 주었는데 없으면 TSP-001.
- 못 읽는 폴더·파일은 그 경로에 TSP-001 하나씩, 나머지는 계속 읽는다.

### 시험 파일

`_test.go`는 **허용하되 파싱하지 않는다**. 근거:

1. 사용자 코드는 그대로 `arts/backend/internal/**`로 복사되고, go 도구는 `_test.go`를 패키지 빌드에서 빼고 `go test`에서만 쓴다. `Funcs` 레지스트리와 생성 코드에 영향이 없다(tangine `Registry.Check`도 시험 파일을 보지 않는다).
2. 사용자 코드의 시험은 바람직하다. 진단하면 시험을 쓰지 말라는 뜻이 된다.
3. 파싱하면 시험 파일의 함수가 `Funcs` 검사(TSV-008·TSV-010)의 대상이 되고, 외부 시험 패키지(`package pay_test`)가 패키지 이름 검사(TSV-001)에 걸린다. 시험 파일에는 다른 규칙이 필요하므로 지금은 읽지 않는다.

`internal/` 바로 아래 `_test.go`는 패키지가 없으므로 다른 `.go`처럼 TSP-003이다.

### `package main`

금지(TSV-003). 생성된 백엔드는 패키지를 import해서 `Funcs`의 함수를 부른다. main 패키지는 import할 수 없으므로 그 함수는 TANGDOWN에서 부를 수 없다.

## 파싱

- 파일마다 `parser.ParseFile(…, parser.AllErrors|parser.SkipObjectResolution)`. `AllErrors`로 첫 10개만이 아니라 모든 오류를 받는다.
- 오류는 `scanner.ErrorList`이고(소스를 바이트로 넘기면 go/parser는 문법 오류만, 늘 이 타입으로 낸다), 원소마다 TSP-002 하나로 편다. 같은 자리의 여러 오류도 합치지 않는다. `Message`는 `Msg`, `Basis`는 원문 전체(`file:line:col: msg`).
- 열: go/token의 `Column`은 줄 첫 바이트부터 센 바이트 수(1부터)여서 `diagnostic.Pos`의 단위와 같다. `diagnostic.ByteCol` 변환은 필요 없다.
- 문법 오류가 있는 파일은 모델에 아무것도 더하지 않는다(부분 AST는 거짓 진단을 낳는다). 패키지 이름·중복 검사에서도 빠진다.

## 단독 규칙

| 코드 | 규칙 | 범위 |
|---|---|---|
| TSV-001 | 한 폴더의 `package` 이름이 같다(이름 순 첫 파일 기준) | 패키지 |
| TSV-002 | 폴더는 패키지거나 중간 폴더다 | 폴더 |
| TSV-003 | `package main` 금지 | 파일 |
| ~~TSV-004~~ | 은퇴: 공개 패키지 함수는 host 함수 꼴이다 → TSV-008·TSV-010 | — |
| ~~TSV-005~~ | 은퇴: rule·value는 `context.Context`를 받지 않는다 → TSV-008 | — |
| TSV-006 | 패키지 수준 이름(함수·타입·변수·상수)은 패키지 전체에서 한 번. `init`·`_` 제외, 메서드는 보지 않음 | 패키지 |
| TSV-007 | `var Funcs`는 정적으로 읽히는 `<tangine>.Registry{…}` 리터럴이다(문자열 리터럴 키, keyed `FuncEntry` 값, 문자열 리터럴 Usage) | 패키지·항목 |
| TSV-008 | `Funcs` 항목은 자기 이름으로 등록한 이 패키지의 공개 rule·do 함수다 | 항목 |
| TSV-009 | `Funcs` 항목의 Usage는 `tangine.ParseUsage`가 받고, rule에는 `out:`이 없다 | 항목 |
| TSV-010 | rule·do 꼴의 공개 패키지 함수는 `Funcs`에 있다(`Funcs`가 없는 패키지도) | 함수 |
| TSV-011 | (custom) 사용자 코드는 I/O를 하지 않는다: I/O 패키지 import 금지, `os` 파일 함수 사용 금지, `os` 점 import 금지. `yongl import` 생성 파일 제외 | import·선택자 |
| TSV-012 | (std) SQL DB 패키지를 직접·간접으로 import하지 않는다 | import |
| TSV-013 | (std) `interface.yaml`에 DB 계약을 적지 않는다 | 파일 |
| TSV-014 | rule·do 꼴의 패키지 함수는 스텁이 아니다(빈 본문, `panic` 하나, 영값만 돌려주는 `return` 하나) | 함수 |
| TSV-015 | (custom) `panic`을 부르지 않는다 | 호출 |
| TSV-016 | (custom) `Context`·`Backing`의 `Get`으로 읽은 값을 comma-ok 없이 단언하지 않는다 | 단언 |
| TSV-017 | (custom) `Unmarshal`의 오류를 버리지 않는다 | 문장 |
| TSV-018 | (custom) 길이를 보지 않은 `x[0]` 금지 | 인덱스 |
| TSV-019 | (custom) 포인터 값 맵 원소의 필드를 바로 읽지 않는다 | 선택자 |
| TSV-020 | (custom) `Get*`·`Find*` 메서드 결과의 필드를 바로 읽지 않는다 | 선택자 |

모두 if 두 단계 이내라 Go로 썼다(tangine 그래프 없음). TSV-018의 가드 수집처럼 갈래가 여럿인 곳은 `switch` 한 단계로 썼다.

### `Funcs` 레지스트리 (TSV-007 ~ TSV-010)

TANGDOWN이 부를 수 있는 함수는 패키지가 export한 `var Funcs = tangine.Registry{…}`의 항목뿐이다(사용자 결정, tangine R2: `registry.go`, `registry_check.go` — exported rule/do 함수는 `Funcs`에 있어야 하고 `Funcs` 키는 그런 함수여야 한다). 예전처럼 공개 함수 전부를 host 함수로 보지 않으므로 rule·do 꼴이 아닌 공개 보조 함수는 허용된다(TSV-004 은퇴). 읽는 방식은 tangdown `pkg/gen`의 정적 읽기(`find_funcs_var.go`, `read_funcs_entries.go`, `read_func_entry.go`)를 따른다.

- **찾기.** 패키지(시험 파일 제외)의 첫 패키지 수준 이름 `Funcs`(var·const spec, 두 번째는 TSV-006)를 그 spec의 자기 초기값과 함께 둔다. 초기값이 없거나(`var Funcs tangine.Registry`, `var a, Funcs = f()`) 호출·변수·다른 타입의 리터럴이면 TSV-007 하나를 `Funcs` 이름에 낸다. 리터럴 타입은 그 파일의 tangine 이름(별칭 포함)으로 쓴 `Registry`여야 한다.
- **항목.** 원소마다: `"키": 값`이 아니거나 키가 문자열 리터럴이 아니면 TSV-007(원소 위치, 이름 모름). 값은 타입을 생략했거나 `<tangine>.FuncEntry`로 쓴 복합 리터럴이고, 필드는 이름을 붙인 `Fn`·`Usage`만, Usage는 문자열 리터럴(raw·interpreted, 생략 = 빈 Usage)이다. 아니면 TSV-007(키 위치)이고 항목은 이름만 남는다(종류 빈 값, `UsageKnown` 거짓) — 이름은 등록된 것으로 센다.
- **종류(TSV-008).** `Fn`은 키와 같은 이름의 식별자이고, 이 패키지 비시험 파일의 공개 패키지 함수 선언(같은 이름이 여럿이면 처음 것)이며, 그 시그니처가 rule이나 do 꼴이다. 아니면 TSV-008이고 종류는 빈 값이다. 비공개 함수는 tangine `Registry.Check`가 exported 함수만 세므로 거절한다.
- **Usage(TSV-009).** `tangine.ParseUsage`(같은 모듈 버전의 실제 함수)로 읽는다. 오류면 그 문구로, rule에 `out:`이 있으면(tangine `validateEntry`) TSV-009이고 `UsageKnown` 거짓, `In`·`Out`은 nil. 종류가 빈 값이어도 Usage는 따로 검사한다.
- **빠진 함수(TSV-010).** 첫 선언 순서로, 종류가 있는(rule·do 꼴) 공개 패키지 함수가 `Funcs` 항목 이름에 없으면 함수 이름에 TSV-010. `Funcs`가 없는 패키지도 해당한다. `Funcs` 리터럴이나 키를 읽지 못했으면(TSV-007) 등록 이름을 몰라 TSV-010을 내지 않는다.
- 같은 키를 두 번 쓴 리터럴은 Go 컴파일러가 거절하지만 yongol은 따로 진단하지 않고 둘 다 기록한다.

| 종류 | 시그니처 | 근거 |
|---|---|---|
| rule | `func(tangine.Context, tangine.Backing) (float64, any)`, 옛 꼴 `(bool, any)`는 deprecated, 다음 정리 때 제거 | tangine `kind_of.go` `KindOf`, `func_kind.go` `KindRule` |
| do | `func(tangine.Context, tangine.Backing) error` | tangine `KindOf` `KindDo`(do와 예전 undo가 같은 꼴, TANGDOWN에서 undo는 없어졌다) |

- 비교는 AST로 한다. 매개변수·결과를 이름 수만큼 펼쳐 타입 열쇠로 바꾼다: 식별자는 이름(`bool`, `any`, `error`), 메서드 없는 `interface{}`는 `any`, `X.Sel`은 X가 그 파일에서 `github.com/tangine/tangine/go/pkg/tangine`의 이름(별칭 또는 `tangine`)이면 `tangine.Sel`, 그 밖은 `?`.
- value 꼴 `(any, error)`은 tangine `KindOf`에서 `KindInvalid`(deprecated)라 rule·do가 아니다. 제네릭 함수도 아니다. `context.Context`를 더 받는 함수는 어느 꼴도 아니어서 따로 검사하지 않는다(TSV-005 은퇴).
- 메서드는 `Funcs`에 넣을 수 없다(Registry는 패키지 함수만). 공개 메서드도 진단하지 않는다.

### I/O 금지 (TSV-011)

층마다 맡는 I/O가 정해져 있다(사용자 결정, `pkg/README.md` "층마다 맡는 I/O"): DB는 model, 외부 API는 `yongl import` 클라이언트, 파일·세션·캐시·큐·메일은 tangstd 함수이고, TANGDOWN 문서가 이들을 불러 값을 넘긴다. 커스텀 함수는 받은 값만 처리한다. 커스텀 함수가 I/O를 하면 features `data`에 안 보이는 DB 접근이나 생성 배선 밖의 외부 호출이 된다. 레거시 XFF-41(`func/` 순수성, 구 yongol `is_forbidden_import.go`)을 이었고, 그 구멍을 메웠다: 구 규칙은 `os` 파일 I/O를 허용했고, 문서(`docs/func.md`)에는 있던 `jackc/pgx`·`lib/pq`가 코드 목록에서 빠져 있었다.

- **대상.** 읽은 `.go` 파일 전부(`_test.go`는 원래 읽지 않는다). package 절 앞 원문에 `// Code generated by yongl import. DO NOT EDIT.` 줄이 그대로 있는 파일은 건너뛴다(`yongl import`가 만든 외부 API 클라이언트는 네트워크를 써야 한다). 표식 글자는 `yongl import`와 함께 고정한 것이고, 다른 생성기의 표식은 면제하지 않는다. 파서가 주석 없이 파싱하므로 원문 줄로 본다.
- **import.** 경로가 금지 목록(`io_names.go` `ioImports`)의 하나이거나 그 하위(`p` 또는 `p/…`; `net/http2`는 `net/http` 아래가 아니다)이고, 허용 예외(`ioImportsAllowed`: `github.com/jackc/pgx/v5/pgtype`과 그 하위, 값 타입만)가 아니면 경로 위치에 진단. 별칭·`_`·점 import 모두 같다.
- **`os`.** import는 허용(`os.Getenv`, `os.ErrNotExist`). 그 파일에서 `os`를 부르는 이름(별칭, 없으면 `os`)으로 쓴 선택자 `<이름>.<함수>`의 함수가 `osFileFuncs`면 진단. 부르지 않고 값으로 넘겨도(`var read = os.ReadFile`) 같은 I/O라 진단한다. `os`의 점 import는 그 함수를 이름 없이 부를 수 있어 그 자체로 진단한다. `go/types`가 없어 `os`라는 이름을 가린 지역 변수, `os`를 변수로 넘기는 꼴은 가려내지 않는다.
- **코드 하나.** import와 `os` 파일 함수를 한 코드로 묶었다. 둘은 같은 규칙(커스텀 함수의 순수성)의 두 탐지 방법이고, 고치는 길(I/O를 TANGDOWN의 model·`yongl import` 클라이언트·tangstd 함수로 옮기고 결과를 인자로 받는다)도 같다. 메시지가 무엇에 걸렸는지(import 경로, `os.<함수>`)를 말한다.
- **판정 경로.** 파일 면제는 맨 앞의 조기 반환, import 판정은 `금지 목록 아래 && !허용 예외 아래` 한 식, `os` 판정은 `switch` 한 단계여서 if 두 단계 이내다. Go로 썼다(tangine 그래프 없음).

### DB 금지 (TSV-012, TSV-013, std만)

- **DuckDB SQL Model**의 예외는 `github.com/tangine/tangmodel/go/pkg/duckdb` 경로와 패키지 폴더의 `go.mod` 선언이 모두 일치하는 `package duckdb`에 한정한다. 직접 참조한 `database/sql`과 `github.com/duckdb/duckdb-go/v2`만 허용한다. 다른 표준 패키지가 이 모델이나 드라이버를 가져오면 TSV-012, 커스텀 함수에서 가져오면 TSV-011이다. TSV-013에는 예외가 없다.
- **TSV-012.** DB 패키지(`db_names.go` `dbImports`: `database/sql`, `github.com/jackc/pgx`, `github.com/lib/pq`, DuckDB SQL 모델·드라이버·바인딩과 그 하위, 단 `ioImportsAllowed`의 `pgx/v5/pgtype`은 값 타입이라 허용)를 import한 자리마다 진단한다. 같은 실행에서 읽은 패키지를 import하고 그 패키지가 (다시 거쳐서라도) DB 패키지를 import하면 그 import 자리에도 진단하고, 메시지에 사슬을 ` → `로 잇는다. 간접은 같은 실행에서 읽은 패키지만 따라간다(모듈 밖 의존성은 소스를 읽지 않는다). `_test.go`는 원래 읽지 않는다.
- **TSV-013.** 패키지 폴더의 `interface.yaml`에서 `dbContractSigns`의 표지(SQL 포트 `ports[].query`, `canonical_ddl`·`canonical_queries`, DDL 문, SQL 질의 문, `postgres`) 중 하나라도 맞으면 첫 자리에 진단한다. YAML을 해석하지 않고 원문 정규식으로 본다(옛 시험과 같다).
- 판정은 if 두 단계 이내라 Go로 썼다(tangine 그래프 없음).

### 스텁 (TSV-014)

레거시 XFF-40(`func/` 함수의 빈 구현)을 이었다. `funcDecl`이 첫 선언을 기록할 때, 시그니처가 rule·do 꼴(종류가 있음)이고 본문이 `stubBody`면 함수 이름에 낸다: 본문이 비었거나, 문장 하나가 `panic(…)` 호출이거나, 결과가 모두 영값(`nil`, `false`, `zeroLiterals`의 `0`·`0.0`·`""`·빈 raw 문자열, 원소 없는 복합 리터럴)인 `return`이다. 본문 없는 선언(어셈블리)은 아니다. 보조 함수·메서드는 꼴이 정해지지 않아 영값 반환이 정상일 수 있으므로 보지 않는다. rule의 `return 0, nil`(판정 없음)도 스텁으로 본다: 실제 rule이 늘 0을 낼 까닭이 없다. std·custom 모두 쓴다.

### 런타임 안전 (TSV-015 ~ TSV-020, custom만)

레거시 PRV-10~PRV-17은 생성 코드의 보존 파일(사람이 채운 구현)을 검사했다. 신용골에는 보존 파일이 없고, 사람이 쓰는 Go 코드는 커스텀 함수뿐이라 그쪽으로 옮겼다. 커스텀 함수는 쓸 수 없는 값에 panic하지 않고 오류를 돌려준다는 한 원칙의 여러 탐지다. 코드를 나눈 것은 고치는 법이 서로 달라서다.

- **대상.** `safety`가 파일마다(`generated()` 파일 제외) 본문 있는 함수 선언(메서드 포함, 패키지 수준 `init` 제외)을 본다. `go/types` 없이 이름으로 맞추므로 가려진 이름·다른 함수의 같은 이름은 가려내지 않는다.
- **TSV-015(PRV-10).** 본문의 `panic(…)` 호출마다. TSV-014가 낸 스텁 host 함수는 중복을 피해 건너뛴다.
- **TSV-016(PRV-11).** 매개변수 중 `<tangine>.Context`·`<tangine>.Backing`의 `Get` 결과를 받은 변수(`v, _ := ctx.Get("k")`, `=` 대입, `var v, ok = backing.Get(…)`의 첫 이름)의 단언 `v.(T)`가 comma-ok 대입(`x, ok := v.(T)`, `var x, ok = …`)이 아니면 낸다. 타입 switch는 `Type`이 없어 해당하지 않는다. 옛 규칙의 `ctx.Value("currentUser").(T)`에 해당하는 신용골 꼴이다.
- **TSV-017(PRV-12).** `json`·`yaml`·`toml`·`xml` 이름(`unmarshalPkgs`)의 `Unmarshal` 호출이 문장 그 자체이거나, 그 결과를 받은 변수(`_` 아님)를 같은 문장 목록의 뒤(또는 `if` 머리라면 조건·본문·else)에서 읽지 않으면 낸다. `_ = json.Unmarshal(…)`은 버리겠다고 적은 것이라 옛 규칙대로 보지 않는다.
- **TSV-018(PRV-14).** `x[0]`(`x`가 이름·선택자 사슬)인데 함수 안에 `len(x)`, `range x`, `x`와 `""` 비교가 없고 `x`가 맵·길이 있는 배열 매개변수도 아니면 낸다. 가드의 위치(인덱스보다 앞인지)는 보지 않는다.
- **TSV-019(PRV-15).** 값이 포인터인 맵(매개변수, 함수 안 선언·대입, 같은 파일의 패키지 수준 선언에서 타입이 보이는 것)의 원소에서 필드를 읽는 `m[k].F`(부르는 `m[k].F()`는 제외). 다른 파일·구조체 필드의 맵은 타입을 몰라 판정하지 않는다.
- **TSV-020(PRV-16).** `x.Get…()`·`x.Find…()`(`getterName`: 접두사 뒤가 비었거나 대문자) 결과의 필드 읽기. 부르는 선택자(nil 안전 getter 사슬)와 import한 패키지 이름(`importNames`, 경로의 마지막 요소 또는 별칭)의 함수는 제외.
- **옮기지 않음.** PRV-13(`rows.Scan` 오류 무시)·PRV-17(자원의 `defer Close` 누락): 커스텀 함수는 DB·파일·네트워크 패키지를 쓸 수 없어(TSV-011) 대상이 생기지 않는다. tangstd는 이 규칙 묶음 밖이다.

## 모델

`[]Package`(경로 순, 폴더가 그 안 폴더보다 먼저). 필드는 `GRAMMAR.md` 4절. `Package.Funcs`는 `Funcs` 레지스트리 항목(소스 순서)이고, 공개 함수 전체 목록은 모델에 두지 않는다. 구조체는 공개·비공개 모두 기록한다: 함수의 입력·출력은 Usage 이름으로 정하지만 구조체를 함수와 잇는 방법은 정해지지 않았기 때문이다. import는 모델에 기록하고, I/O 패키지만 TSV-011로 막는다(그 밖의 범위 제한은 정하지 않았다).

## 아직 정하지 않은 것

| 항목 | 지금 | 후보 |
|---|---|---|
| host 함수 ↔ 입력·결과 구조체 연결 | 모든 구조체 기록 | 이름 규약(`<Func>Input`/`<Func>Result`) |
| Usage 타입 이름 ↔ 패키지 타입 | 이름만 기록(`In`·`Out`) | Usage의 Go 타입 이름이 그 패키지·import에 있는지 |
| import 범위 | 기록만, I/O 패키지는 TSV-011 | 표준 라이브러리 + tangine + 같은 모듈만 |
| 빌드 제약(`//go:build`, `_linux.go` 같은 GOOS/GOARCH 접미) | 모두 읽는다(같은 이름을 두 파일에 두면 TSV-006) | 빌드 제약을 읽어 대상 플랫폼 파일만 |
| `_test.go` 검사 | 읽지 않음 | 외부 시험 패키지 이름(`<pkg>_test`)만 검사 |
| 패키지 이름 ≠ 폴더 이름 | 검사하지 않음 | 린트(TSL) |
| 폴더 이름 `vendor`, 중첩 `internal` | 검사하지 않음 | go 도구 규칙대로 진단 |

## 교차 규칙 후보 (구현하지 않음)

| 후보 | 대조 |
|---|---|
| TANGDOWN `internal/<경로>` 참조의 패키지가 있다 | TANGDOWN `tangdown:참조` ↔ `Package.Path` |
| TANGDOWN이 부르는 함수가 그 패키지 `Funcs`에 등록돼 있다(레거시 XFS-39, tangdown R2) | `Set.HostRefs()`(경로·이름) ↔ `Package.Funcs`(`Funcs` 레지스트리 항목의 `Name`) |
| 종류가 맞는다: 규칙 노드 ↔ `rule`, do 문장 ↔ `do`(`Func.Kind`가 빈 값이면 TSV-007·TSV-008이 이미 냈으므로 건너뜀) | `HostRef.Kind` ↔ `Func.Kind` |
| do 문장의 인자 이름 ↔ Usage `in:`, 출력 이름 ↔ `out:`(`UsageKnown`일 때만) | TANGDOWN do 인자·출력 ↔ `Func.In`·`Func.Out` |
| 사용자 패키지끼리의 import는 manifest `backend.module` 경로를 쓴다(`<module>/internal/<경로>`), 그 패키지가 있다 | `Import.Path` ↔ manifest `backend.module` ↔ `Package.Path` |
| TANGDOWN이 사용자 코드를 모듈 전체 경로(`<module>/internal/…`)로 참조하지 않는다(`internal/…`로) | TANGDOWN Go import 경로 ↔ manifest `backend.module` |
| 쓰이지 않는 `Funcs` 항목(TANGDOWN이 부르지 않음) | 린트 후보 |

### TSV-021 · DoFunc의 HTTP 오류 상태 지정 금지

일반 DoFunc은 조회 결과를 맥락에 쓰고 실패 원인을 전달한다. HTTP 상태 선택은 Controller와 업무에 명시한 `tangstd/errors.Response`가 담당한다. 예를 들어 세션이 없으면 `found=false`를 반환하고, 업무에서 필요한 거절을 결정한다.

Go AST에서 DoFunc과 같은 패키지의 이름 있는 보조 함수를 따라가며 `tangstd/errors`의 `New`, `Wrap`, `Response` 호출과 `ServiceError`의 상태 지정을 검사한다. 외부 패키지 내부와 동적 디스패치는 추적하지 않는다.
