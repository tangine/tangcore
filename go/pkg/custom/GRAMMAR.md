# Go host 함수 문법서 (`specs/internal/**/*.go`, tangstd)

TANGDOWN이 부르는 특수기능 함수(host 함수: rule, do)와 그 보조 코드는 사용자가 직접 Go로 써서 `specs/internal/` 아래에 둔다. 10번 SSOT **TS**(tangstd·커스텀 함수)이고, 선언이 아니라 Go 코드로 된 유일한 SSOT다: host 함수의 등록(`var Funcs`)과 Usage 계약, 그리고 그 구현을 담는다. 승인 잠금(`.yongol`) 대상은 아니다. tangdown `pkg/custom`(`ParseDir`, 명령 `tangdown check custom [PATH]`)이 파싱하고 배치·Go 문법·`Funcs` 레지스트리·빈 host 함수·I/O 금지·런타임 안전(panic, 단언, 오류 무시, 인덱스, nil 역참조)을 검사하며, yongol(`yongl check`)이 이를 부른다. tangstd 모듈의 함수도 같은 규칙(배치 규칙 제외)으로 검사하고, I/O 금지 대신 DB 금지(TSV-012, TSV-013, 6절)를 쓴다. 파서는 Go 표준 AST(`go/parser`, `go/ast`, `go/token`)만 쓴다. 타입 검사(`go/types`)·빌드·실행은 하지 않는다. 진단 코드는 `TSP-`(파싱·배치)·`TSV-`(검증)이며 모두 check(오류)다.

## 1. 파일 위치

```
specs/
├── manifest.yaml
└── internal/
    ├── pay/
    │   ├── charge.go        ← 패키지 internal/pay
    │   ├── charge_test.go   ← 시험(읽지 않음)
    │   └── README.md        ← 메모(무시)
    └── notify/
        └── mail/
            └── send.go      ← 패키지 internal/notify/mail (notify/는 중간 폴더)
```

- **폴더 하나 = Go 패키지 하나**다. 깊이는 자유(`internal/**`): 패키지 안에 패키지를 둘 수 있다.
- 패키지의 **참조 경로**는 `internal/<폴더 경로>`다(`internal/pay`, `internal/notify/mail`). TANGDOWN `tangdown:참조`에 이 경로를 그대로 쓴다(`` `결제` 는 `internal/pay` 에서 참조한다 ``).
- 생성할 때 폴더를 경로 그대로 `arts/backend/internal/**`로 복사한다. 생성기는 `internal/`에 자기 코드를 쓰지 않는다(사용자 전용).
- 사용자 코드 안에서 다른 사용자 패키지를 import할 때는 manifest `backend.module` 모듈 경로를 쓴다(`<backend.module>/internal/pay`). 복사할 때 고쳐 쓰지 않는다. 파서는 import를 기록만 하고, 모듈 경로 대조는 교차 검사가 맡는다.

| 놓인 자리 | 처리 |
|---|---|
| `internal/<경로>/*.go` | 읽는다. 폴더의 패키지 |
| `internal/*.go` (패키지 폴더 없이 바로 아래, `_test.go`도) | 읽지 않고 TSP-003 |
| `*_test.go` (패키지 폴더 안) | 허용, 읽지 않는다(go test 몫) |
| `testdata/` 폴더 | 무시(시험 자료, go 도구와 같다) |
| `.md` 파일(메모, README), 이름이 `.`으로 시작하는 파일·폴더(`.gitkeep`) | 무시 |
| `.go`·`.md`가 아닌 파일(`.GO`, `.txt`, `go.mod`, `.json` …), 어느 단계든 | 읽지 않고 TSP-004 |
| 이름이 `_`로 시작하는 파일·폴더(go 도구가 건너뛴다) | 읽지 않고 TSP-005 |
| 이름이 import 경로 요소가 아닌 폴더(공백, 한글 …) | 읽지 않고 TSP-006 |
| `.go` 파일도 읽은 하위 폴더도 없는 폴더(`.md`·`_test.go`만, 빈 폴더) | TSV-002 |

- 폴더 이름: ASCII 글자·숫자로 시작하고 글자·숫자·`_`·`.`·`-`만, 점으로 끝나지 않는다.
- 넘기는 경로가 specs 폴더(`manifest.yaml`이 있는 폴더 → 그 아래 `internal/`)이거나 그 `internal` 폴더면 이 절의 배치 규칙을 쓴다. specs 폴더에 `internal/`이 없으면 사용자 코드가 없는 것이고 진단하지 않는다. 그 밖의 폴더는 Go 패키지(또는 패키지 트리)로 읽고 배치 규칙(TSP-003, TSP-004, TSV-002)은 쓰지 않는다.

## 2. 패키지

- 한 폴더의 `.go` 파일(`_test.go` 빼고)은 모두 같은 `package` 이름을 쓴다(TSV-001). 이름 순 첫 파일이 패키지 이름을 정한다. 폴더 이름과 같게 쓰기를 권한다.
- `package main`은 쓰지 않는다(TSV-003). 생성된 백엔드가 패키지를 import해 `Funcs`의 함수를 부르므로 import할 수 없는 main 패키지의 함수는 부를 수 없다.
- 패키지 수준 이름(함수·타입·변수·상수)은 패키지의 모든 파일에 걸쳐 한 번만(TSV-006). `init`과 `_`는 여러 번 써도 된다. 메서드는 보지 않는다.
- Go 문법 오류는 go/parser 문구 그대로 오류마다 TSP-002(줄·바이트 열). 문법 오류가 있는 파일은 모델에 아무것도 더하지 않는다.

## 3. 부를 수 있는 함수: `Funcs` 레지스트리

TANGDOWN이 부를 수 있는 함수는 패키지가 export한 **`var Funcs = tangine.Registry{…}`에 등록된 것뿐**이다(tangine R2, tangdown `TANGEUL.ko.md` "부를 수 있는 함수 — `Funcs`"). 등록하지 않은 공개 함수는 TANGDOWN이 부르지 않는 보조 함수다. 메서드는 등록할 수 없고 검사하지 않는다.

```go
var Funcs = tangine.Registry{
	"Charge": {Fn: Charge, Usage: `
in:
  order-id: string
  amount: int64
out:
  receipt: string
`},
}
```

- `tangine`은 `github.com/tangine/tangine/go/pkg/tangine`이다. 별칭을 붙여도 된다(`tm "…/tangine"` → `tm.Registry`, `tm.Context`).
- yongol은 빌드하지 않고 소스에서 `Funcs`를 읽으므로 **리터럴로 쓴다**: 패키지 수준 `var Funcs`를 `<tangine>.Registry{…}` 복합 리터럴로 초기화하고, 키는 문자열 리터럴, 값은 이름을 붙인 `FuncEntry` 리터럴 `{Fn: 함수이름, Usage: 문자열 리터럴}`이다(타입 `tangine.FuncEntry{…}`를 써도 되고, Usage는 raw·interpreted 문자열 모두, 빼면 빈 Usage). 함수 호출로 만든 `Funcs`, 상수 키·상수 Usage, 이름 없는 `{Charge, "…"}`은 TSV-007이다.
- 항목 하나는 함수 하나를 **자기 이름으로** 등록한다: 키 = `Fn`의 Go 함수 이름이고, `Fn`은 이 패키지(`_test.go` 빼고)에 선언한 공개 패키지 함수이며 rule이나 do 꼴이다. 아니면 TSV-008(`Fn` 없음, 키와 이름이 다름, 변수·다른 패키지 함수·비공개 함수, 제네릭, 그 밖의 꼴).
- rule·do 꼴의 공개 함수는 모두 `Funcs`에 있어야 한다(TSV-010, `Funcs`가 없는 패키지도). `Funcs`나 그 키를 읽을 수 없으면(TSV-007) 등록 이름을 몰라 TSV-010은 내지 않는다.

| 종류 | 시그니처 | TANGDOWN 자리 |
|---|---|---|
| rule | `func(tangine.Context, tangine.Backing) (float64, any)` (옛 꼴 `(bool, any)`는 deprecated, 다음 정리 때 제거) | 사안의 `` `별칭`.`함수` 쓰는 `` 규칙 노드 |
| do | `func(tangine.Context, tangine.Backing) error` | do 문장 `` {이름: 값} 로 `별칭`.`함수` 해서 {출력이름: 맥락["키"]} 에 쓴다 ``, `` `F` 한다 `` |

- 매개변수 이름은 자유이고, `any`는 `interface{}`로 써도 된다.
- value 꼴 `func(tangine.Context, tangine.Backing) (any, error)`은 deprecated라 등록할 수 없다(TSV-008). 결과는 do 함수가 Usage `out:`으로 내놓는다(`backing.Set`). undo는 TANGDOWN에서 없어졌고 꼴은 do와 같다.
- I/O(DB, 네트워크)는 do가 하고 결과를 맥락에 쓴다. DB는 `yongol/model` do로만 닿는다.

### Usage

`Usage`는 YAML이고 `in:`·`out:` 두 키만 둔다. 각각 kebab-case 이름 → Go 타입 이름의 맵이며 소스 순서가 매개변수 순서다. `tangine.ParseUsage`로 읽고, 거부하면 그 문구로 TSV-009다. YAML이 잘못 읽을 타입(`[]T`, `*T`)은 따옴표로 감싼다(`list: "[]map[string]any"`). rule은 판정만 하므로 `out:`이 없다(있으면 TSV-009). TANGDOWN do 문장의 인자 이름은 `in:`, 출력 이름은 `out:`의 이름이다.

```go ok pay/charge.go
package pay

import (
	"errors"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// Funcs lists the functions TANGDOWN may call from this package.
var Funcs = tangine.Registry{
	"Overdue": {Fn: Overdue, Usage: `
in:
  order-id: string
`},
	"Charge": {Fn: Charge, Usage: `
in:
  order-id: string
  amount: int64
out:
  receipt: string
`},
}

// ChargeInput is what Charge reads from the Context.
type ChargeInput struct {
	OrderID string `json:"order_id"`
	Amount  int64  `json:"amount"`
}

// Overdue is a rule: +1 when the order is past its due date, -1 otherwise.
func Overdue(ctx tangine.Context, backing tangine.Backing) (float64, any) {
	return -1, nil
}

// Charge is a do function: it charges the order.
func Charge(ctx tangine.Context, backing tangine.Backing) error {
	return charge(ctx)
}

// Amount is an exported helper; TANGDOWN does not call it.
func Amount(cents int64) int64 { return cents / 100 }

func charge(ctx tangine.Context) error {
	if ctx == nil {
		return errors.New("no context")
	}
	return nil
}
```

```go ok notify/mail/send.go
package mail

import (
	tm "github.com/tangine/tangine/go/pkg/tangine"
)

// Funcs lists the functions TANGDOWN may call from this package.
var Funcs = tm.Registry{
	"Send": {Fn: Send},
}

// Send is a do function.
func Send(c tm.Context, s tm.Backing) error {
	c.Set("sent", true)
	return nil
}
```

### I/O를 하지 않는다 (TSV-011, 커스텀 함수만)

커스텀 함수는 **순수 계산만** 한다. TANGDOWN이 넘긴 값만 처리해 돌려주고, 읽고 쓰는 일은 층마다 맡은 곳이 한다. TANGDOWN 문서가 model을 불러 데이터를 가져오고, 함수를 불러 처리하고, model로 써 넣는다.

| 하려는 일 | 맡는 곳 |
|---|---|
| DB 읽기·쓰기 | model(`specs/dbs/<DB>/models/**`의 sqlc 쿼리)을 TANGDOWN에서 부른다 |
| 외부 API 호출 | `yongl import`가 외부 OpenAPI에서 만든 클라이언트를 TANGDOWN에서 부른다 |
| 파일·세션·캐시·큐·메일 | tangstd 함수를 TANGDOWN에서 부른다 |
| 계산·변환·판정 | 커스텀 함수(여기) |

- **금지 import**(하위 경로 포함): `database/sql`, `github.com/jackc/pgx`(단 `github.com/jackc/pgx/v5/pgtype`과 그 하위는 값 타입이라 허용), `github.com/lib/pq`, DuckDB SQL 모델·드라이버·바인딩, `net/http`, `net/rpc`, `net/smtp`, `google.golang.org/grpc`, `os/exec`, `io/ioutil`, `github.com/redis/go-redis`, `github.com/go-redis/redis`, `github.com/aws/aws-sdk-go`, `github.com/aws/aws-sdk-go-v2`. 별칭·`_`·점 import도 같다.
- **`os` 파일 함수 금지**: `os`는 import해도 되지만(`os.Getenv`) 파일·폴더를 여는·읽는·쓰는·지우는 함수(`Open`, `OpenFile`, `Create`, `ReadFile`, `WriteFile`, `ReadDir`, `Mkdir`, `MkdirAll`, `MkdirTemp`, `CreateTemp`, `Remove`, `RemoveAll`, `Rename`, `Stat`, `Lstat`, `Chdir`, `DirFS`, `Truncate`, `Symlink`, `Link`, `Chmod`, `Chown`)는 쓰지 않는다. 별칭(`import xos "os"`)으로 써도, 부르지 않고 값으로 넘겨도 같다. `os`의 점 import(`import . "os"`)도 금지다.
- **제외**: package 절 앞에 `// Code generated by yongl import. DO NOT EDIT.` 줄이 그대로 있는 파일(`yongl import`가 만든 외부 API 클라이언트, 네트워크를 써야 한다)과 `_test.go`(읽지 않는다).

```go ok price/price.go
package price

import (
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"
)

// Total adds the tax to the amount; it only computes on its arguments.
func Total(amount int64, rate float64) int64 { return amount + int64(float64(amount)*rate) }

// DefaultRate reads the configured rate; os.Getenv is not file I/O.
func DefaultRate() float64 {
	r, _ := strconv.ParseFloat(os.Getenv("TAX_RATE"), 64)
	return r
}

// Cents turns a numeric column value into cents.
func Cents(n pgtype.Numeric) int64 { return n.Int.Int64() }
```

### 빈 host 함수를 두지 않는다 (TSV-014)

`Funcs`에 넣을 rule·do 꼴의 패키지 함수(공개·비공개 모두)는 실제로 일을 한다. 본문이 비었거나, 문장이 `panic(…)` 하나뿐이거나, 영값(`nil`, `false`, `0`, `0.0`, `""`, 빈 복합 리터럴 `T{}`)만 돌려주는 `return` 하나뿐이면 스텁으로 보고 함수 이름에 TSV-014를 낸다(레거시 XFF-40). tangstd·커스텀 둘 다 쓰고, rule·do 꼴이 아닌 보조 함수와 메서드는 보지 않는다. rule이 판정 값을 정하지 않고 `return 0, nil`만 하는 것도 스텁이다.

### 런타임에 터지지 않는다 (TSV-015 ~ TSV-020, 커스텀 함수만)

커스텀 함수는 쓸 수 없는 값을 받으면 panic하지 않고 오류를 돌려준다. 생성 서버는 host 함수의 panic을 요청 하나의 오류로 돌리지 못한다. 레거시 PRV-10~PRV-16(보존 파일 검사)을 사용자 코드에 옮겼다. 메서드를 포함한 본문 있는 함수 선언을 보고, 패키지 수준 `init`과 생성 파일(`// Code generated … DO NOT EDIT.`)은 건너뛴다. `go/types`가 없어 변수는 함수 안에서 이름으로 맞춘다.

| 코드 | 금지 | 바르게 |
|---|---|---|
| TSV-015 | `panic(…)` 호출(TSV-014가 이미 낸 스텁 host 함수의 `panic` 하나는 빼고) | `return …, err` |
| TSV-016 | `tangine.Context`·`tangine.Backing` 매개변수의 `Get`으로 읽은 값의 단일 값 단언 `v.(T)` | `x, ok := v.(T)`(`!ok`면 오류), 타입 switch, `tangine.Arg` |
| TSV-017 | `json`·`yaml`·`toml`·`xml`의 `Unmarshal` 결과를 버림(호출만 하는 문장, 또는 오류를 받은 변수를 뒤에서 읽지 않음). `_ =`로 받는 것은 버리겠다는 결정이라 보지 않는다 | `if err := json.Unmarshal(…); err != nil { return …, err }` |
| TSV-018 | `x[0]`인데 함수 안 어디에도 `len(x)`, `range x`, `x == ""`/`x != ""`가 없고, `x`가 맵·길이 있는 배열 매개변수도 아님 | `if len(x) == 0 { return …, err }` |
| TSV-019 | 값이 포인터인 맵(`map[K]*V`, 매개변수·함수 안·같은 파일 패키지 수준 선언)의 `m[k].F` 필드 읽기 | `v, ok := m[k]; if !ok \|\| v == nil { … }` |
| TSV-020 | 메서드 `Get`·`Find`(또는 `Get`·`Find` 뒤 대문자: `GetUser`, `FindByID`) 결과의 필드 읽기 `x.GetUser().Name`. 결과에 메서드를 부르는 것(`x.GetUser().Name()`)과 import한 패키지 함수(`pkg.GetX().F`)는 보지 않는다 | `u := x.GetUser(); if u == nil { … }` |

DB 결과 `Scan`(PRV-13)과 자원의 `defer Close`(PRV-17)는 옮기지 않았다: 커스텀 함수는 DB·파일·네트워크를 열 수 없다(TSV-011).

```go ok checkout/checkout.go
package checkout

import (
	"encoding/json"
	"errors"
)

// Line is one order line.
type Line struct{ Qty int }

// First returns the first line, or an error when there is none.
func First(lines []Line) (Line, error) {
	if len(lines) == 0 {
		return Line{}, errors.New("checkout: no lines")
	}
	return lines[0], nil
}

// Decode reads lines from raw JSON and returns the decode error.
func Decode(raw []byte) ([]Line, error) {
	var lines []Line
	if err := json.Unmarshal(raw, &lines); err != nil {
		return nil, err
	}
	return lines, nil
}

// Qty reads the quantity of line id without panicking on a missing key.
func Qty(byID map[string]*Line, id string) (int, error) {
	l, ok := byID[id]
	if !ok || l == nil {
		return 0, errors.New("checkout: unknown line")
	}
	return l.Qty, nil
}
```

## 4. 모델

`ParseDir`는 패키지마다 `Package`를 돌려준다(경로 순, 폴더가 그 안 폴더보다 먼저).

| 필드 | 뜻 |
|---|---|
| `Path` | 참조 경로 `internal/<폴더 경로>` |
| `Dir`, `Name`, `Files` | 폴더, 패키지 이름, 파싱된 `.go` 파일 |
| `Funcs` | `var Funcs` 레지스트리 항목(소스 순서): 키 이름·종류(`rule`·`do`, `Fn`이 이 패키지의 rule·do 함수가 아니거나 항목을 읽을 수 없으면 빈 값)·Usage `in:`/`out:` 이름·Usage가 바르게 읽혔는지(`UsageKnown`)·키 위치. `Funcs`가 없으면 비어 있다 |
| `Structs` | 패키지 수준 구조체: 이름·위치, 필드마다 이름·타입 원문·태그·위치 |
| `Imports` | 파일마다의 import: 경로·별칭·위치(기록만) |

host 함수의 입력·출력은 Usage 이름으로 정하고, 구조체를 함수와 잇는 방법은 정하지 않았다. 지금은 모든 구조체를 기록한다.

## 5. 자주 틀리는 것

| 틀린 것 | 바른 것 |
|---|---|
| `specs/internal/pay.go` | `specs/internal/pay/pay.go` (TSP-003) |
| `Funcs` 없이 `func Charge(ctx tangine.Context, backing tangine.Backing) error` | `var Funcs = tangine.Registry{"Charge": {Fn: Charge}}` (TSV-010) |
| `var Funcs = newFuncs()` | `var Funcs = tangine.Registry{…}` 리터럴 (TSV-007) |
| `"Pay": {Fn: Charge}` | `"Charge": {Fn: Charge}` — 키는 함수 이름 (TSV-008) |
| `"Fee": {Fn: Fee}`, `func Fee(ctx tangine.Context, backing tangine.Backing) (any, error)` (value 꼴) | `func Fee(ctx tangine.Context, backing tangine.Backing) error`, Usage `out:` (TSV-008) |
| rule에 `Usage: "out:\n  late: bool\n"` | rule은 `out:` 없이 (TSV-009) |
| `Usage: "in:\n  list: []string\n"` | `list: "[]string"` 따옴표 (TSV-009) |
| `package main` | `package pay` (TSV-003) |
| TANGDOWN에 `github.com/acme/app/internal/pay`로 참조 | `internal/pay` |
| `specs/internal/pay/rates.json` | `specs/internal/pay/testdata/rates.json` (TSP-004) |
| 커스텀 함수에서 `os.ReadFile`, `net/http`, `database/sql`, `pgxpool` | TANGDOWN에서 tangstd 함수·`yongl import` 클라이언트·model을 불러 결과를 인자로 넘긴다 (TSV-011) |
| `func Charge(ctx tangine.Context, backing tangine.Backing) error { return nil }` | 실제로 일을 한다(결과를 `backing.Set`) (TSV-014) |
| `user, _ := ctx.Get("user"); u := user.(*User)` | `u, ok := user.(*User); if !ok { return … }` (TSV-016) |
| `json.Unmarshal(raw, &v)`만 부름 | 오류를 확인해 돌려준다 (TSV-017) |
| `items[0]` | 먼저 `len(items) == 0`을 본다 (TSV-018) |

## 6. 표준 모듈의 SQL Model 경계 (TSV-012, TSV-013)

표준 Go 모듈과 그 하위 모듈은 파일·세션·캐시 I/O를 처리하므로 TSV-011 대신 TSV-012와 TSV-013을 쓴다. `specs/internal` 배치는 항상 커스텀 규칙을 적용한다.

별도 SQL Model인 `github.com/tangine/tangmodel/go/pkg/duckdb` 모듈의 루트 패키지 `duckdb`만 `database/sql`과 `github.com/duckdb/duckdb-go/v2`를 직접 가져올 수 있다. 패키지 경로와 자체 `go.mod` 선언이 모두 일치해야 한다. 이 모듈의 하위 패키지와 다른 드라이버에는 예외가 없다.

- **DB import 금지(TSV-012)**: `database/sql`, `github.com/jackc/pgx`(`pgx/v5/pgtype`과 그 하위 제외), `github.com/lib/pq`, DuckDB SQL 모델·드라이버·바인딩과 그 하위. 같은 실행에서 읽은 다른 패키지를 거쳐 닿아도 그 import 자리에 진단한다(메시지에 사슬).
- **DB 계약 금지(TSV-013)**: 패키지의 `interface.yaml`에 SQL 포트(`query:`), `canonical_ddl`·`canonical_queries`, DDL·SQL 문, `postgres` 구현을 적지 않는다.

### TSV-021 · DoFunc의 HTTP 오류 상태 지정 금지

일반 DoFunc은 조회 결과를 맥락에 쓰고 실패 원인을 전달한다. HTTP 상태 선택은 Controller와 업무에 명시한 `tangstd/errors.Response`가 담당한다. 예를 들어 세션이 없으면 `found=false`를 반환하고, 업무에서 필요한 거절을 결정한다.

Go AST에서 DoFunc과 같은 패키지의 이름 있는 보조 함수를 따라가며 `tangstd/errors`의 `New`, `Wrap`, `Response` 호출과 `ServiceError`의 상태 지정을 검사한다. 외부 패키지 내부와 동적 디스패치는 추적하지 않는다.
