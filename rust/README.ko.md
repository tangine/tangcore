# tango (Rust): `check custom`

[English](README.md)

Go `tango check custom`을 Rust로 옮긴 검사기다. Rust 호스트 함수(rule, do)가
toulmin/rust 함수 계약을 따르는지 검사한다. 쓰임은 둘이다. tangostd/rust를
검사하고, 사용자의 custom 함수를 검사한다.

소스는 [syn](https://docs.rs/syn)으로 읽기만 한다. 검사 대상을 빌드하거나
실행하거나 가져오지 않는다.

## 설치

```sh
cargo install --path rust   # tango 저장소에서. toulmin은 ../../toulmin/rust에서 가져온다
```

설치하지 않고 이 폴더에서 `cargo run -- check custom [PATH]`로 돌려도 된다.
`LazyLock`이 있는 Rust(1.80 이상)와, tango 옆의 toulmin 저장소가 필요하다.

## 사용

```sh
tango check custom [PATH]   # PATH 기본값은 "."
```

PATH는 폴더다. 검사기는 이렇게 읽는다.

- 크레이트(`Cargo.toml`에 `[package]` 이름이 있는 폴더) 안에서는 `src/`만
  읽는다. `target`, `tests`, `benches`, `examples`, `src/bin`과 숨은 항목은
  건너뛴다.
- 모듈 폴더 하나가 패키지 하나다(toulmin `Registry::check`와 같다). 패키지는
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
| 3 | 내부 오류(tango 버그). |

### std와 custom

플래그는 없다. PATH나 그 위에서 가장 가까운, `[package]` 이름이 있는
`Cargo.toml`이 정한다. 이름이 `tangostd`면 **std**, 그 밖에는(매니페스트가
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
| TSV-009 | check | `toulmin::parse_usage`가 usage를 거부하거나, rule에 `out:`이 있다. | 둘 다 |
| TSV-010 | check | rule·do 시그니처의 `pub fn`이 제 폴더 `FUNCS`에 없다. | 둘 다 |
| TSV-011 | check | custom 코드가 I/O 경로를 쓴다(`use`, `extern crate`, 코드의 경로, 매크로 안의 경로): `std::fs`, `std::net`의 소켓, `std::os::unix::{fs,net}`, `std::process::{Command,Child,Stdio}`, tokio·async-std의 `fs`/`net`/`process`, HTTP·gRPC·메일·Redis·S3 클라이언트(`reqwest`, `ureq`, `hyper`, `tonic`, `lettre`, `redis`, `s3`, `aws_sdk_*` 등), DB 크레이트. 파일마다 경로별 첫 사용에 찍는다. | custom |
| TSV-012 | check | tangostd가 DB 크레이트(tangostd/rust `tests/no_db.rs`의 목록: `sqlx`, `postgres`, `tokio-postgres`, `diesel`, `rusqlite` 등)에 닿는다. `Cargo.toml` `[dependencies]` 항목(dev-dependencies는 허용), 그 크레이트를 부르는 경로, 그 크레이트에 닿는 이번 실행의 다른 모듈을 부르는 경로가 대상이고, 사슬을 문구에 적는다. | std |
| TSV-013 | check | tangostd `interface.yaml`이 DB 계약을 선언한다. Go와 같은 표지를 쓴다: `query:` 포트, `canonical_ddl`/`canonical_queries`, DDL, SQL 문, `postgres`. | std |

rule은 `fn(&dyn Context, &[Rc<dyn Spec>]) -> Result<(f64, Option<Rc<dyn Any>>), Box<dyn Error>>`다.
예전 `(bool, …)` 결과도 아직 된다. do는
`fn(&dyn Context, &[Rc<dyn Spec>]) -> Result<(), Box<dyn Error>>`다. 타입은
`std::`, `core::`, `alloc::`, `toulmin::` 경로를 붙여 써도 된다. 매개변수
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
  tangostd/rust `tests/no_db.rs`처럼 `Cargo.toml` `[dependencies]`의 DB
  크레이트도 그 줄에 알린다.
- **타입 정보 없음.** go/types 없는 Go 검사기처럼, 이름은 쓰인 경로로
  맞춘다. toulmin 타입에 대한 `use toulmin as t` 별칭은 따라가지 않는다.
