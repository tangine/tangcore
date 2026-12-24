# pkg/custom

## 변경이력

- 2026-12-04: (yongol `pkg/custom`) 초기 작성. 사용자 Go 코드 `specs/internal/**/*.go`를 Go 표준 AST로 파싱하는 `ParseDir`, 모델(`Package`·`Func`·`Kind`·`Struct`·`Field`·`Import`), 진단 코드 `CFP-`/`CFV-`(`codes.yaml`, `CodeInfos`), 문법서 `GRAMMAR.md`(`Grammar`)
- 2026-12-05: (yongol) host 함수 판별을 시그니처 꼴에서 `var Funcs = tangine.Registry{…}` 레지스트리(tangine R2)로 바꿨다. `Func`는 `Funcs` 항목(`Name`, `Kind`, `In`, `Out`, `UsageKnown`, `Pos`), `Kind`는 `KindRule`·`KindDo`뿐(value 꼴 거절, undo 없음). CFV-004·CFV-005 은퇴, CFV-007~CFV-010 신설. Usage는 `tangine.ParseUsage`로 읽는다
- 2026-12-11: (yongol) 10번 SSOT "TS (tangstd·커스텀 함수)". 진단 접두사 `CFP`/`CFV` → `TSP`/`TSV`(번호 그대로, 옛 코드는 `codes.yaml`의 `legacy`). 커스텀 함수 I/O 금지 TSV-011 신설
- 2026-12-11: yongol `pkg/custom`을 tangdown `pkg/custom`으로 옮겼다(사용자 결정, 이곳이 유일한 원본이고 yongol은 import한다). 진단 형식(`Diagnostic`, `Pos`, `Level`, `CodeInfo`, `Compare`, `Sort`, `String`)을 yongol `pkg/diagnostic` 규격대로 이 패키지에 두었다. 명령 `tangdown check custom [PATH]`. 검사 대상을 specs 폴더뿐 아니라 Go 패키지·패키지 트리로 넓히고, 가장 가까운 `go.mod`의 모듈로 tangstd(std)와 custom을 가른다: TSV-011은 custom만, 새 TSV-012(DB import, 직접·간접)·TSV-013(`interface.yaml` DB 계약)은 std만(tangstd 루트 시험 `TestNoDBImport`·`TestNoDBContract`가 하던 검사)
- 2026-12-11: 레거시 XFF-40, PRV-10~PRV-16을 옮겼다. TSV-014(rule·do 함수 스텁, std·custom), custom만 TSV-015(`panic`)·TSV-016(`Context`·`Backing` `Get` 값의 comma-ok 없는 단언)·TSV-017(`Unmarshal` 오류 무시)·TSV-018(길이 확인 없는 `x[0]`)·TSV-019(포인터 값 맵 원소의 필드 읽기)·TSV-020(`Get*`·`Find*` 결과의 필드 읽기). PRV-13(`Scan`)·PRV-17(`defer Close`)은 TSV-011로 대상이 없어 옮기지 않았다
- 2026-12-24: 이 패키지에 두었던 진단 모델 사본(`Diagnostic`, `Pos`, `Level`, `Phase`, `CodeInfo`, `Example`, `Compare`, `Sort`, `codes.yaml` 도구)을 없애고 tangstd `go/pkg/diagnostic`을 직접 쓴다(사용자 결정: 진단 모델은 한 곳). 코드·문구·출력은 그대로다

## 역할

TANGDOWN이 부르는 Go host 함수(rule, do — 패키지의 `var Funcs = tangine.Registry{…}`에 등록한 것)와 그 보조 코드를 읽어 함수 계약으로 검사한다. 대상은 둘이다:

- **custom**: 사용자가 쓴 커스텀 함수(yongol specs의 `specs/internal/**`, 또는 아무 Go 모듈). 받은 값만 처리하고 I/O를 하지 않는다(TSV-011).
- **std** 그룹은 tangstd, tangmodel, tangauth, tangweb, tangbiz, tanginfra, tangast의 Go 모듈과 하위 모듈이다. SQL 접근은 TSV-012·TSV-013으로 제한한다. 별도 `tangmodel/go/pkg/duckdb` 모듈의 루트 패키지에만 `database/sql`과 DuckDB Go 드라이버 직접 참조를 허용한다.

파싱 결과는 모델(`[]Package`)이고, yongol은 `yongol.Fullstack.Custom`에 담아 교차 검사에 쓴다.

- 파싱은 `go/parser`, `go/ast`, `go/token`만. `go/types`, `golang.org/x/tools/go/packages`, 빌드·실행은 쓰지 않는다. 타입은 원문 문자열이다.
- 폴더 하나 = Go 패키지 하나, 깊이 자유.

## 진입점

| 이름 | 시그니처 | 설명 |
|---|---|---|
| `ParseDir` | `(path string) ([]Package, []diagnostic.Diagnostic)` | PATH 아래를 읽는다(아래 "대상"). 패키지는 경로 순, 진단은 `diagnostic.Compare`(파일·줄·열·코드) 순이고 같으면 메시지 순 |
| `CodeInfos` | `() []diagnostic.CodeInfo` | `codes.yaml`의 코드 전부(TSP·TSV) |
| `Grammar` | `string` | 문법서 `GRAMMAR.md`(embed). 바른 예(`go ok` 블록)는 `TestGrammar`가 `ParseDir`로 진단 0을 확인 |

### 대상

| PATH | 읽는 곳 | 패키지 `Path` | 배치 규칙 |
|---|---|---|---|
| `manifest.yaml`이 있는 폴더(yongol specs) | 그 아래 `internal/`(없으면 빈 결과) | `internal/<경로>` | 적용(TSP-003, TSP-004, TSV-002) |
| 부모에 `manifest.yaml`이 있는 `internal` 폴더 | 그 폴더 | `internal/<경로>` | 적용 |
| 그 밖의 폴더 | 그 폴더(자신도 패키지일 수 있다)와 그 아래 | 모듈 안이면 import 경로, 아니면 상대 경로(`.`은 루트) | 없음(`.go` 아닌 파일은 무시) |

std·custom은 PATH에서 위로 가장 가까운 `go.mod`의 `module`로 정한다. 플래그는 없다.

## 진단 형식

tangstd `go/pkg/diagnostic`의 `Diagnostic`을 쓴다(한 줄 꼴은 `String()`의 `file:line:col: CODE [level]: message`). `Phase`는 TSP가 `parse`, TSV가 `validate`이고, `Basis`는 Go 문법 오류(TSP-002)의 원문만 싣고, `End`·`Advice`·`OperationID`는 비운다. 열은 바이트 단위(go/token 그대로), `Level`은 `check`·`lint`, 코드는 `TS[PVL]-NNN`이다(P·V는 check, L은 lint. 글자와 수준은 `diagnostic.CheckCode`로, `TS` 접두사는 이 패키지의 시험이 확인한다).

## 모델

| 타입 | 필드 |
|---|---|
| `Package` | `Path`, `Dir`, `Name`, `Files`, `Funcs`, `Structs`, `Imports` |
| `Func` | `Name`, `Kind`, `In`, `Out`, `UsageKnown`, `Pos` — `var Funcs` 레지스트리 항목 하나(소스 순서). `Fn`이 이 패키지의 rule·do가 아니거나 항목을 못 읽으면 `Kind` 빈 값, Usage가 무효면 `UsageKnown` 거짓 |
| `Kind` | `KindRule`, `KindDo` |
| `Struct` | `Name`, `Pos`, `Fields` — 패키지 수준 구조체 전부 |
| `Field` | `Name`(임베드는 빈 값), `Type`(원문), `Tag`(따옴표 벗긴 값), `Pos` |
| `Import` | `Name`(별칭), `Path`, `Pos` |

## 진단 코드

| 코드 | 대상 | 요약 |
|---|---|---|
| TSP-001 | 공통 | 폴더·`.go` 파일을 못 읽음 |
| TSP-002 | 공통 | Go 문법 오류(go/parser 오류마다 하나) |
| TSP-003 | specs 배치 | `internal/` 바로 아래 `.go` |
| TSP-004 | specs 배치 | `.go`·`.md` 아닌 파일 |
| TSP-005 | 공통 | `_`로 시작하는 파일·폴더(go 도구가 무시) |
| TSP-006 | 공통 | import 경로 요소가 아닌 폴더 이름 |
| TSV-001 | 공통 | 한 폴더의 `package` 이름 불일치 |
| TSV-002 | specs 배치 | `.go`도 하위 패키지 폴더도 없는 폴더 |
| TSV-003 | 공통 | `package main` |
| TSV-004 | — | (은퇴) host 함수 꼴이 아닌 공개 함수 |
| TSV-005 | — | (은퇴) `context.Context`를 받는 rule·value |
| TSV-006 | 공통 | 패키지 수준 이름 중복 |
| TSV-007 | 공통 | `var Funcs`를 정적으로 읽을 수 없음 |
| TSV-008 | 공통 | `Funcs` 항목이 이 패키지의 공개 rule·do 함수가 아님 |
| TSV-009 | 공통 | `Funcs` 항목의 Usage 무효(`tangine.ParseUsage` 오류, rule의 `out:`) |
| TSV-010 | 공통 | rule·do 꼴의 공개 함수가 `Funcs`에 없음 |
| TSV-011 | custom | I/O 패키지 import나 `os` 파일 함수(`yongl import` 생성 파일 제외) |
| TSV-012 | std | SQL Model 경계 밖의 DB 패키지·DuckDB 모델 직접 참조와 같은 실행에서 발견한 간접 참조 |
| TSV-013 | std | `interface.yaml`이 DB 계약을 적음(SQL 포트, canonical DDL·쿼리, SQL 문, postgres 구현) |
| TSV-014 | 공통 | rule·do 꼴 함수가 스텁(빈 본문, `panic` 하나, 영값만 돌려주는 `return` 하나) |
| TSV-015 | custom | `panic` 호출 |
| TSV-016 | custom | `tangine.Context`·`Backing`의 `Get` 값을 comma-ok 없이 단언 |
| TSV-017 | custom | `json`·`yaml`·`toml`·`xml` `Unmarshal` 오류를 확인하지 않음 |
| TSV-018 | custom | 길이를 확인하지 않은 `x[0]` |
| TSV-019 | custom | 포인터 값 맵 원소의 필드를 바로 읽음(`m[k].F`) |
| TSV-020 | custom | `Get*`·`Find*` 메서드 결과의 필드를 바로 읽음 |

규칙의 근거는 `RULES.md`, 쓰는 법은 `GRAMMAR.md`. 코드 목록의 SSOT는 `codes.yaml`이고 `codes_gen.go`는 거기서 `diagnostic.GenerateCodes`로 만든다(시험이 생성물과 같은지 확인한다).

## CLI

`tangdown check custom [PATH]`(PATH 기본 `.`): 진단을 정렬해 한 줄에 하나씩 `String()`으로 stdout에 쓰고 `check N, lint M`을 붙인다. check 진단이 있으면 종료 1. yongol은 `yongl check`(specs 전체)에서 `yongol.ParseAll`로 이 패키지를 부르고, `yongl explain`은 `CodeInfos`로 TS 코드를 찾는다.

### TSV-021 · DoFunc의 HTTP 오류 상태 지정 금지

일반 DoFunc은 조회 결과를 맥락에 쓰고 실패 원인을 전달한다. HTTP 상태 선택은 Controller와 업무에 명시한 `tangstd/errors.Response`가 담당한다. 예를 들어 세션이 없으면 `found=false`를 반환하고, 업무에서 필요한 거절을 결정한다.

Go AST에서 DoFunc과 같은 패키지의 이름 있는 보조 함수를 따라가며 `tangstd/errors`의 `New`, `Wrap`, `Response` 호출과 `ServiceError`의 상태 지정을 검사한다. 외부 패키지 내부와 동적 디스패치는 추적하지 않는다.
