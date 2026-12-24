# tangdown (Rust) — `gen`, `check custom`

[한국어 문서](README.ko.md)

TANGEUL 문서를 Rust로 변환하고 호스트 함수를 검사한다. Rust 호스트 함수(rule, do)가
tangine/rust 함수 계약을 따르는지 검사한다. 쓰임은 둘이다. tangstd/rust를
검사하고, 사용자의 custom 함수를 검사한다.

소스는 [syn](https://docs.rs/syn)으로 읽기만 한다. 검사 대상을 빌드하거나
실행하거나 가져오지 않는다.

## Rust 코드 생성

```sh
tangdown gen ./rules -t rust -o rules.rs
tangdown gen example.tangdown.md > example.rs
```

영어 또는 한국어 TANGEUL 문서 하나나 폴더 바로 아래의 `*.tangdown.md`를 읽는다.
폴더 안의 문서는 같은 패키지에 속해야 하며 Rust 모듈 하나를 생성한다.
대상의 기본값은 `rust`다. 출력 경로를 생략하면 표준 출력에 쓴다.
기존 폴더에 출력할 때는 입력 파일 이름에 `.rs` 확장자를 붙이고, 입력이 폴더면
`tangdown.rs`에 쓴다.

생성한 모듈은 `tangine`을 사용한다. 표준 함수를 호출하면 `tangstd`도 필요하다.
`mod rules;`로 모듈을 읽고, 직접 작성한 함수는 `tangine::Registry`에
문서에 쓴 함수명이나 `별칭.함수명`으로 등록한다. 표준 함수만 쓰면 빈 레지스트리로 충분하다.
생성 시 이웃 저장소의 `tangstd/rust/src`가 있으면 함수명, 종류, 인자명을 대조한다.
실행 시 등록된 함수의 종류를 확인하고 사안 판정과 업무 실행 오류를 호출자에게 돌려준다.

```rust
let ctx = tangine::MapContext::new();
let hosts = tangine::Registry::default();
let (verdict, evidence) = rules::evaluate("gate", &ctx, &hosts)?;
rules::execute("inspect", &ctx, &hosts)?;
```

사안은 규칙 조합, 공격, 배제, 가중치, 전체·존재 판정을 지원한다.
업무는 필수값, 조건과 부정 조건, 확신, 한 번만, 입출력 블록, 중첩 반복을 지원한다.
같은 조건 사안은 실행 범위마다 한 번 평가한다. 항목별 맥락에서 상위 값을 읽을 수 있고
쓰기 결과는 해당 항목에만 남는다. 한 번만 실행하는 단계의 성공 기록은 가장 안쪽 항목부터
바깥 항목까지의 위치를 키로 삼아 루트 맥락에 남긴다. 사안의 필수값은 주석으로 기록하고
업무의 필수값은 해당 단계에 도달할 때 검사한다. 목록은 기본형 벡터 또는 `Vec<Rc<dyn Any>>`로,
레코드는 `HashMap<String, Rc<dyn Any>>`로 전달한다.

사안을 성공적으로 평가하면 현재 맥락에 사안 이름별 최신 판정이 남는다.
규칙과 업무 인자에서 `판정["검사"]`는 전체 기록을, `판정["검사"]["verdict"]`는
최종 판정값을, `판정["검사"]["results"]`는 결론 한 건을 담은
`Vec<tangine::EvalResult>`를 읽는다.
`판정` 자리에 `맥락["judgments"]`를 써도 된다. 참조할 때 새로 평가하지 않으며
출력 경로로는 쓸 수 없다. 항목별 반복에서 새 판정은 해당 항목에만 남는다.

내부 업무가 있으면 `INTERNAL`에 문서명, 이벤트명 또는 간격 원문, 선택적 주기가
선언 순서로 담긴다. 호스트가 이벤트나 틱마다 `internal(index, &ctx, &hosts)`를
호출한다. 틱 사이에 같은 맥락을 유지하면 한 번만 실행한 기록도 유지된다.
종료 조건이 성립하면 `true`가 반환된다. 오류는 호스트에 전달하며 주기 실행과
재시도는 호스트가 관리한다. 항목별 반복은 업무에서만 허용한다.

다른 패키지 사안 호출, 근거 계약, 보고 수준, 타입이 명시된 필수값,
시각 기반 일정과 문자열 목록 리터럴 이외의 정의는 생성 단계에서 거부한다.
Rust로 직접 생성하고 syn으로 문법을 검사한다. 타입 검증은 호스트 크레이트에서 빌드할 때 이뤄진다.

## 설치

```sh
cargo install --path rust   # from the tangcore repository; tangine is taken from ../../tangine/rust
```

설치하지 않고 이 폴더에서 `cargo run -- check custom [PATH]`로 돌려도 된다.
`LazyLock`이 있는 Rust(1.80 이상)와, tangcore 옆의 tangine 저장소가 필요하다.

## 사용

```sh
tangdown check custom [PATH]   # PATH defaults to "."
```

PATH는 폴더다. 검사기는 이렇게 읽는다.

- 크레이트(`Cargo.toml`에 `[package]` 이름이 있는 폴더) 안에서는 `src/`만
  읽는다. `target`, `tests`, `benches`, `examples`, `src/bin`과 숨은 항목은
  건너뛴다.
- 모듈 폴더 하나가 패키지 하나다(tangine `Registry::check`와 같다). 패키지는
  그 폴더의 `.rs` 파일들이고, `mod.rs`·`lib.rs`·`main.rs`가 `FUNCS`를
  등록한다. 경로는 `crate::mod::...`다.
- 크레이트 밖의 폴더는 상대 경로를 이름으로 한 느슨한 패키지로 읽는다.
- `tests.rs`, `*_test.rs`, `#[test]`·`#[cfg(test)]` 아래 항목은 뺀다.

진단은 한 줄에 하나씩 stdout에 찍는다. 파일, 줄, 칸, 코드 순으로 정렬하고
맨 끝에 개수 줄을 둔다.

```
file:line:col: CODE [level]: message
check N, lint M
```

줄과 칸은 1부터 세고, 칸은 바이트로 센다. 파일·폴더 전체에 대한 진단은
`0:0`에 찍는다. 종료 코드는 Go와 같다.

| 종료 | 언제 |
|---|---|
| 0 | check 진단이 없다. lint만 있어도 0이다. |
| 1 | check 진단이 있거나, PATH가 없거나 폴더가 아니다. stderr에 `PATH: N check diagnostics`, `PATH: not a folder`, `PATH: <오류>`가 찍힌다. |
| 2 | 사용법 오류: PATH가 둘 이상, 모르는 플래그, 모르는 명령. stderr에 `Error: …`와 사용법이 찍힌다. |
| 3 | 내부 오류(tangdown 버그). |

### std와 custom

플래그는 없다. PATH나 그 위에서 가장 가까운, `[package]` 이름이 있는
`Cargo.toml`이 정한다. 이름이 `tangstd`면 **std**, 그 밖에는(매니페스트가
없어도) **custom**이다.

## 규칙

코드는 모두 단일 출처 `../go/pkg/custom/codes.yaml`에서 온다.
`src/codes.rs`의 단위 시험이 그 파일을 읽어, 여기서 내는 코드가 그곳의 살아
있는 코드이고 Go 이름이 같은지 확인한다.

| 코드 | 수준 | Rust에서 검사하는 것 | 대상 |
|---|---|---|---|
| TSP-001 | check | 폴더나 `.rs` 파일을 읽을 수 없다. 나머지는 계속 읽는다. | 둘 다 |
| TSP-002 | check | syn이 `.rs` 파일을 거부한다. 오류 위치에 찍고 그 파일은 뺀다. | 둘 다 |
| TSP-006 | check | `src/` 아래 폴더 이름이 Rust 모듈 이름(ASCII 식별자, `_` 아님)이 아니다(예: `my-pay`). 그 안의 파일은 읽지 않는다. | 둘 다 |
| TSV-003 | check | 바이너리 크레이트다(`src/lib.rs` 없이 `src/main.rs`). 가져올 수 없으니 호스트 함수를 부를 수 없다. `fn main`에 찍는다. | 둘 다 |
| TSV-006 | check | 모듈 폴더 하나에 공개 함수나 `FUNCS`가 두 번 선언됐다. 뒤의 선언에 찍는다. | 둘 다 |
| TSV-007 | check | `FUNCS`를 정적으로 읽을 수 없다. `pub static FUNCS: LazyLock<Registry> = LazyLock::new(\|\| Registry(BTreeMap::from([...])))`(또는 `BTreeMap::new()`)이고, 원소마다 `("Key", FuncEntry { func: Func::Rule(name) 또는 Func::Do(name), usage: "..." })`이며 키와 usage가 문자열 리터럴이어야 한다. `FUNCS`나 키를 못 읽으면 그 폴더에는 TSV-010을 내지 않는다. | 둘 다 |
| TSV-008 | check | `FUNCS` 항목이 제 폴더의 rule·do 함수가 아니다: `func` 없음, `Func::Rule(name)`·`Func::Do(name)`이 아님, 키가 PascalCase가 아니거나 snake_case가 함수 이름과 다름(`"IsPaid"` → `is_paid`), 폴더에 선언되지 않음, `pub` 아님, 제네릭·`const`·`async`·`unsafe`·`extern`, 시그니처가 틀림, do 함수에 `Func::Rule`(또는 반대). 폐기된 값 형태 `-> Result<Option<Rc<dyn Any>>, Box<dyn Error>>`는 따로 알린다. | 둘 다 |
| TSV-009 | check | `tangine::parse_usage`가 usage를 거부하거나, rule에 `out:`이 있다. | 둘 다 |
| TSV-010 | check | rule·do 시그니처의 `pub fn`이 제 폴더 `FUNCS`에 없다. | 둘 다 |
| TSV-011 | check | custom 코드가 I/O 경로를 쓴다(`use`, `extern crate`, 코드의 경로, 매크로 안의 경로): `std::fs`, `std::net`의 소켓, `std::os::unix::{fs,net}`, `std::process::{Command,Child,Stdio}`, tokio·async-std의 `fs`/`net`/`process`, HTTP·gRPC·메일·Redis·S3 클라이언트(`reqwest`, `ureq`, `hyper`, `tonic`, `lettre`, `redis`, `s3`, `aws_sdk_*` 등), DB 크레이트. 파일마다 경로별 첫 사용에 찍는다. | custom |
| TSV-012 | check | tangstd가 DB 크레이트(tangstd/rust `tests/no_db.rs`의 목록: `sqlx`, `postgres`, `tokio-postgres`, `diesel`, `rusqlite` 등)에 닿는다. `Cargo.toml` `[dependencies]` 항목(dev-dependencies는 허용), 그 크레이트를 부르는 경로, 그 크레이트에 닿는 이번 실행의 다른 모듈을 부르는 경로가 대상이고, 사슬을 문구에 적는다. | std |
| TSV-013 | check | tangstd `interface.yaml`이 DB 계약을 선언한다. Go와 같은 표지를 쓴다: `query:` 포트, `canonical_ddl`/`canonical_queries`, DDL, SQL 문, `postgres`. | std |

rule은 `fn(&dyn Context, &[Rc<dyn Spec>]) -> Result<(f64, Option<Rc<dyn Any>>), Box<dyn Error>>`다.
예전 `(bool, …)` 결과도 아직 된다. do는
`fn(&dyn Context, &[Rc<dyn Spec>]) -> Result<(), Box<dyn Error>>`다. 타입은
`std::`, `core::`, `alloc::`, `tangine::` 경로를 붙여 써도 된다. 매개변수
이름은 자유다.

## Go와 다른 점

- **내지 않는 코드.** TSP-005: cargo는 `_` 이름을 건너뛰지 않는다. TSV-001:
  Rust에는 package 절이 없다. TSP-003, TSP-004, TSV-002: yongol 관련이라
  Go에만 해당한다. TSV-004, TSV-005: 폐기됐다.
- **패키지 단위.** Go 패키지가 폴더이듯, 여기서도 Rust 모듈 폴더가 단위다.
  파일 모듈(`src/pay.rs`)은 그 파일이 놓인 폴더에 속한다.
- **바이너리 크레이트(TSV-003).** Go에서 `package main`은 가져올 수 없다.
  Rust에서는 `src/lib.rs` 없이 `src/main.rs`만 있는 크레이트가 그렇다.
- **I/O(TSV-011).** Go는 import 경로와 os 파일 함수 호출을 본다. Rust에는
  import 목록이 따로 없으니, `use` 별칭을 펼친 뒤 코드가 부르는 모든 경로를
  본다. Go는 `net/http`, `net/rpc`, `net/smtp`를 막는다. Rust에서는
  `std::net`의 소켓을 막고, 주소 타입(`IpAddr` 등)은 허용한다. yongl 생성
  파일 예외는 두지 않는다. yongl import는 Go만 쓰기 때문이다.
- **DB 가져오기(TSV-012).** Go는 코드의 import만 본다. Rust는
  tangstd/rust `tests/no_db.rs`처럼 `Cargo.toml` `[dependencies]`의 DB
  크레이트도 그 줄에 알린다.
- **타입 정보 없음.** go/types 없는 Go 검사기처럼, 이름은 쓰인 경로로
  맞춘다. tangine 타입에 대한 `use tangine as t` 별칭은 따라가지 않는다.

### 사안 속성

번호 목록 앞에서 `- 순환 가능하다.`, `- 알파는 1.5이다.`, `- 지수는 2이다.`를 각각 한 번까지 순서 없이 선언한다. 기본값은 비순환, 알파 1, 지수 1이다. 두 수는 유한한 양의 십진수로 비순환 사안에도 적용된다. 순환은 하나의 일반 결론에 도달하는 반박에만 허용한다.

사안의 번호 목록 앞에 `- 알파는 맥락["조정"]["알파"] 이다.`, `- 지수는 맥락["지수"] 이다.`처럼 쓸 수 있다. 각 속성은 상수와 맥락 참조 중 하나로 한 번만 선언한다. 생략하면 1이다. 앞 사안의 판정을 활용하려면 업무에서 판정을 유한한 양수로 변환해 맥락에 저장한다. 평가를 시작할 때 값을 읽고 순환 중에는 고정한다. 참조한 값이 없거나 유한한 양수가 아니면 평가 오류다.
