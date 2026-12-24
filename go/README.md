# tangdown

[![version](https://img.shields.io/badge/version-v1.0.2-blue)](https://github.com/tangine/tangdown/releases)

[한국어 문서](README.ko.md)

TANGEUL은 [tangine](https://github.com/tangine/tangine) 규칙 엔진 위에 컴파일되는 마크다운 정책 언어다. 이 모듈은 tangine을 의존성으로 가져온다(`github.com/tangine/tangine/go/pkg/tangine`, 버전은 [go.mod](go.mod)). `tangdown:사안` 블록은 `tangine.Graph`로 그대로 컴파일되며 판정만 한다. 실행은 `tangdown:업무`·`tangdown:내부` 본문의 do 문장이 사안을 조건으로(`면`/`가 아니면`) 또는 조건 없이 순서대로 하고, 감사용 정적 effect summary를 제공한다(`undo` 보상은 결정 대기). 이 저장소는 TANGEUL 도구 체인(파서, 검증기, 평가기, Go 코드 생성기, 한·영 코덱, `.geul` 이진 스트림, `tangdown` CLI용 호스트 함수)을 담는다.

판정은 세 층이다. 원자 판정은 규칙 함수(Go 호스트 함수, 또는 tangstd `expression` 패키지의 비교 함수 `IsAtLeast`·`IsIn`·`IsNotEmpty` 등을 `tangdown:규칙`의 호스트 규칙으로 선언)가 하고, 조합(근거·반박·예외·무효다·배제한다·다른 사안 `판정`)은 사안이 하고, 결론은 tangine 평가가 낸다. 조건식 규칙 문법(`` <조건> `n` 이다 ``)은 없어졌다(TGP-020).

> [!IMPORTANT]
> **먼저 프로그램이 답해야 할 질문을 쓴다.** “이 파일에 위반 사항이 하나라도 있는가?”를 상위 사안으로 삼고, 독립적인 위반 사유를 하위 사안으로 나눈다. 반박과 예외는 실제로 영향을 받는 사안에 둔다.
>
> 반복문이나 콜백을 작성하거나 새 문법을 제안하기 전에 기존 사안을 조합해 답할 수 있는지 확인한다. 각 파일에 대해 작업을 실행할 때는 업무의 `각 … 에 대하여`를 쓴다.
>
> [파일 검증 사안 설계 예시](MANUAL.md#design-a-judgment-from-the-top-down)

사안의 번호 목록 앞에 `- 알파는 맥락["조정"]["알파"] 이다.`, `- 지수는 맥락["지수"] 이다.`처럼 쓸 수 있다. 각 속성은 상수와 맥락 참조 중 하나로 한 번만 선언한다. 생략하면 1이다. 앞 사안의 판정을 활용하려면 업무에서 판정을 유한한 양수로 변환해 맥락에 저장한다. 평가를 시작할 때 값을 읽고 순환 중에는 고정한다. 참조한 값이 없거나 유한한 양수가 아니면 평가 오류다.

## 사안의 지지 간선

아래 두 근거는 같은 결론을 지지한다. 세기를 생략하면 1이고 명시하면 0부터 1까지 소수점 아래 네 자리까지 허용한다.

```markdown
## tangdown:사안
- `전진가능` 의 경우에
  1. `경로확보` 는 일반 규칙이다
  2. `지도일치` 는 일반 규칙이다
  3. `시야확보` 는 일반 규칙이다
  4. `지도일치` 면 `경로확보` 를 지지한다
  5. `시야확보` 면 `경로확보` 를 0.5의 세기로 지지한다
```

양수 판정만 지지 신호를 보낸다. 지지와 반박을 합쳐 최종 주장은 하나여야 한다. 순환은 사안에서 `순환 가능하다.`를 선언해야 하며 순환 밖의 주장에 도달해야 한다. 현재 지지 간선은 Go 코드 생성과 한·영 Markdown 변환에서 지원하며 `.geul` 저장은 오류를 반환한다.

## 시스템과 틱 (Go)

한 그래프는 하나의 사안을 판정한다. 여러 사안이 서로의 직전 판정을 근거로 삼을 때 사안과 업무 사이에 시스템을 선언한다. 아래 예시는 세 사안이 이미 정의된 문서의 일부다.

```markdown
## tangdown:Systems
- System `MNIST` runs for at most 10 ticks
  1. judge `four`
  2. judge `nine`
  3. stop if `done`

## tangdown:Provides
- provides `classify`
  1. execute system `MNIST`
```

- 같은 문서의 여러 업무가 시스템을 호출할 수 있다. 사안은 같은 패키지에서 찾는다.
- 틱 상한은 양의 정수다. 일반 사안과 종료 사안은 각각 하나 이상 필요하다. 같은 사안을 두 번 넣을 수 없다.
- 한 틱은 관측 → 판정 → 행동 → 종료판정 순서로 진행한다. 관측과 행동은 선택 사항이며 do 문장을 실행한다. 그 조건에는 이 시스템의 판정 단계에 참여하는 사안만 쓴다. 단계별로 쓰는 형식은 [TANGEUL.ko.md](../TANGEUL.ko.md#시스템의-관측판정행동종료판정-go)를 참조한다.
- 일반 사안은 모두 직전 틱의 같은 스냅샷을 읽는다. 같은 틱에 다른 사안이 낸 결과를 보지 않으므로 나열 순서가 판정에 영향을 주지 않는다. 첫 틱에는 기존 판정을 쓰고 없는 판정은 0으로 시작한다. 종료 사안은 방금 얻은 일반 판정을 읽고, 다른 종료 사안은 직전 값으로 본다.
- 틱은 `순환 가능하다.`를 선언한 사안 내부의 반복과 다르다. 내부 반복은 규칙 함수의 결과를 고정하고 한 번의 판정 안에서 수렴값을 구한다. 틱은 관측과 규칙 평가를 다시 하며 수렴을 보장하지 않는다.
- 종료 사안 중 하나라도 양수면 종료한다. 상한에 도달해도 마지막 판정과 근거를 `맥락["judgments"]`에 남긴다. 독립적인 입력에는 새 맥락을 쓴다.
- Markdown 검사와 Go 코드 생성을 지원한다. 시스템을 담은 문서의 GEUL 저장은 지원하지 않는다.

## 설치

```bash
cd ../../tangdown
yongl check yongol
yongl gen yongol artifacts
(cd artifacts/backend && GOWORK=off go build -o ../tangdown ./cmd/tangdown)
export PATH="$PWD/artifacts:$PATH"
```

## 사용법

```bash
tangdown encode policy.md -o policy.geul   # absorb the .md surface into a .geul stream (locale auto-detected)
tangdown check md policy.md                # check one document (.md or .geul): validate + lint + Funcs
tangdown check md services/                # package-check every TANGDOWN package under it, recursively
tangdown check custom internal/            # check the Go host functions (rule, do) under it against the function contract
tangdown effects policy.geul pay           # static effect summary of endpoint "pay"
tangdown gen services/ --target go -o out/ # check, then generate every package under it: out/<package dir>/*.go
tangdown gen policy.md -t go -o out/       # check, then generate the package of the document's directory into out/
tangdown gen policy.geul -t go             # check, then generate one .geul document to stdout (-o DIR: DIR/policy.go)
tangdown decode policy.geul                # render the stream back to text (mode-1, byte-identical)
tangdown decode policy.geul --locale ko    # render the same stream as a Korean audit surface (mode-2)
```

`tangdown check md <경로>`는 파일이면 그 파일 하나만(문서 하나짜리 패키지 — 단일 문서 규칙) 검사한다. `.md`는 `## tangdown:` 섹션 머리의 언어(한국어·영어)로 파싱하고 `.geul`은 타일링을 확인하고 읽는다. 디렉터리면 그 아래를 재귀로 돌며 TANGDOWN 문서가 든 디렉터리마다 한 패키지로 패키지 검사(`registry.CheckPackage`: 문서별 규칙 + 패키지 규칙)를 한다. TANGDOWN 문서가 없는 디렉터리와 TANGDOWN이 아닌 파일은 건너뛴다. 오류가 없는 문서(패키지)는 이어서 `gen.CheckFuncs`로 Funcs를 검사한다. 진단은 오류·경고 모두 stderr에 한 줄씩 `path:line:col: CODE severity: message`(예: `orders/b.md:7:3: TGV-030 error: …`) 꼴로, 경로·줄·열 순으로 낸다. 줄·열은 1부터 세고 모르면 0이다. Funcs 검사 오류도 진단(TGV-033~037, 참조 Go 패키지를 읽지 못하면 TGV-040)이라 다른 진단과 함께 정렬해 낸다. 오류가 없으면 stdout에 `ok`를 쓰고 종료 0(경고만 있어도 0), 오류가 있으면 종료 1이다.

`tangdown check`는 자기 경로 인자 없이 하위 명령 둘만 갖는 묶음이다: `md`는 TANGDOWN 문서를, `custom`은 Go 호스트 함수를 검사한다. `tangdown check`만 부르면 도움말을 내고, 다른 인자는(옛 꼴 `tangdown check <경로>`도) 모르는 명령으로 종료 2다.

`tangdown check custom [PATH]`(PATH 기본 `.`)는 폴더(패키지 하나 또는 패키지 트리) 아래 Go 호스트 함수 — `rule`·`do` — 를 함수 계약으로 검사한다. `go/parser`만 쓰고 빌드·실행하지 않는다: Go 문법, 패키지 규칙, `var Funcs = tangine.Registry{…}` 등록(공개 rule·do 함수는 모두 등록, 항목은 모두 그런 함수, `Usage` 올바름), 대상별 규칙. 대상은 플래그 없이 가장 가까운 `go.mod`의 모듈로 정한다: tangstd 모듈(`github.com/tangine/tangstd/go` 또는 그 아래)은 DB에 닿으면 안 되고(TSV-012 직접·자기 패키지를 거친 DB import, TSV-013 `interface.yaml` DB 계약), 나머지(custom) 코드는 I/O를 하면 안 된다(TSV-011). yongol specs 폴더(`manifest.yaml`이 있음)는 그 `internal/`을 가리키고 specs 배치 규칙(TSP-003, TSP-004, TSV-002)도 받는다. 진단은 `pkg/diag`가 아니라 yongol 진단 규격을 따른다: stdout에 한 줄씩 `file:line:col: CODE [level]: message`, 정렬한 뒤 `check N, lint M`. 코드는 TSP/TSV/TSL-NNN이고 [pkg/custom/codes.yaml](pkg/custom/codes.yaml)에 있다. check 진단이 있으면 종료 1이다. [pkg/custom/README.md](pkg/custom/README.md) 참고.

`tangdown check md <dir>`·`tangdown gen <dir>`이 받은 디렉터리의 `.tgignore`는 그 탐색에서 디렉터리를 뺀다. 문법과 동작은 gitignore와 같다(filefunc `.ffignore`와 같음): `#` 주석, `!`로 되살리고 마지막에 맞은 패턴이 이김, 끝 `/`는 디렉터리에만, 앞·중간 `/`는 그 디렉터리에 고정, `*`·`?`·`[...]`는 `/`를 넘지 않음, `**`는 여러 단계, 제외된 디렉터리 안은 되살릴 수 없음. 그 파일 하나만 읽고 위쪽 폴더는 찾지 않으며, 없으면 아무것도 빼지 않는다(기본 제외 없음). 빠진 디렉터리는 패키지가 아니므로 검사도 생성도 하지 않는다. 검사하는 문서의 참조가 빠진 TANGDOWN 패키지를 가리키면 오류(TGV-039)다 — 생성 코드가 생성하지 않은 패키지를 import하게 되기 때문이다. 파일을 직접 지정하면(`tangdown check md a.md`, `tangdown gen a.md`) `.tgignore`와 상관없이 처리한다. `.tgignore`는 디렉터리(패키지) 단위로 정한다 — 문서 파일 하나를 가리키는 패턴은 그 문서를 패키지에서 빼지 않는다.

`tangdown gen <경로> --target go -o <폴더>`는 먼저 `<경로>`를 `tangdown check md <경로>`와 똑같이 검사한다(디렉터리는 그 아래 모든 패키지, `.md`는 그 디렉터리의 패키지, `.geul`은 그 문서 하나, Funcs 검사 포함). 오류 진단이 하나라도 있으면 `tangdown check md`가 내는 것과 같은 줄을 stderr에 내고 종료 1, 아무것도 생성하지 않는다. 경고는 stderr에 내고 생성을 이어 간다. `--target`(`-t`)은 필수이고 대상은 `go`뿐이다 — 없거나 모르는 값이면 사용법 오류(종료 2)다. 디렉터리나 `.md`는 패키지마다(`translatego.Translate`) `-o` 아래, 입력에서의 상대 위치에 생성한다(`services/shop` → `out/shop`): 문서마다 문서 파일 이름의 `.go` 하나와 `tangdown_helpers.go`. 이 파일만 쓴다 — 같은 이름의 파일은 덮어쓰고 `-o` 아래 다른 파일은 건드리지 않으며 아무것도 지우지 않는다. `.geul`은 문서 하나(도우미 함수 포함)를 `-o`가 없으면 stdout으로, 있으면 `<폴더>/<이름>.go`로 쓴다(`.go`로 끝나는 `-o`는 오류). 생성 코드는 다른 TANGDOWN 패키지를 그 패키지 **문서** 디렉터리의 Go import 경로로 가져오고 자기 패키지의 호스트 함수를 한정 없이 부르므로, `-o`가 입력 디렉터리 자신일 때(`tangdown gen services -t go -o services`) 그대로 빌드된다. Go 패키지를 가리키는 참조 경로는 언어 중립 논리 경로다([TANGEUL §논리 경로](../TANGEUL.ko.md#논리-경로)): `tangdown/<pkg>`는 `github.com/tangine/tangcore/go/pkg/<pkg>`, `tangstd/<pkg>`는 `github.com/tangine/<standard-module>/go/pkg/<pkg>`로 가져오고, 그 밖의 경로는 프로젝트 루트 — 문서에서 가장 가까운 `go.mod`의 module — 기준이다(`internal/pay` → `<module>/internal/pay`). 독립 모듈의 공개 생성 패키지는 전체 Go import 경로로 참조한다. 내장 패키지와 internal 경로에는 논리 경로를 사용한다(TGP-026).

오류는 stderr에 한 번만 출력한다(사용법 안내는 사용법 오류일 때만). 종료 코드: 0 성공(경고만 있음), 1 검증·파싱 오류나 I/O 오류, 2 사용법 오류, 3 내부 오류. [MANUAL.md](MANUAL.md#commands) 참조.

```
$ tangdown encode pkg/parser/testdata/transfer.md -o transfer.geul

$ tangdown check md transfer.geul
ok

$ tangdown effects transfer.geul transfer
do   bank.withdraw        once (can withdraw / balance sufficient)
undo bank.refund               (can withdraw / balance sufficient)
do   bank.deposit         once (can deposit / recipient valid)
do   log.TransferComplete      (can deposit / recipient valid)
```

이 출력은 예전 모델(사안에 do/undo/run을 붙인 꼴)에서 만든 것이라 지금과 맞지 않다. 지금 명세에서 effect summary는 업무 자신의 do 문장이다(갱신한 출력은 대기 중).

## 패키지

| 패키지 | 설명 | 주요 API |
|---|---|---|
| `pkg/tangdown` | 생성 코드가 쓰는 런타임: saga 보상, once 가드 | `Required`, `InitCompensation`, `PushCompensation`, `Compensate`, `OnceDone`, `Review` |
| `pkg/ast`, `pkg/parser` | 로케일 독립 AST, 마크다운 → AST | `parser.Parse` |
| `pkg/validate`, `pkg/effects` | 구조 검증과 lint, 정적 effect summary 분석기 | `validate.Diagnose`, `validate.Validate`, `effects.Closure` |
| `pkg/diag` | 파서·검증기가 함께 쓰는 진단 코드와 진단 목록(진단 한 건은 tangstd `diagnostic.Diagnostic`). 코드표는 [DIAGNOSTICS.ko.md](../DIAGNOSTICS.ko.md) | `diag.List`, `diag.Errorf`, `diag.FromError` |
| `pkg/eval`, `pkg/gen`, `pkg/materialize`, `pkg/types` | 참조 평가기, Go 코드 생성, 파일 목록 스냅샷, 필드 타입 | `eval.CompileDocument`, `gen.GenerateWithOptions` |
| `pkg/codec/en`, `pkg/codec/ko`, `pkg/codec/scan` | 로케일 무관 span 스캐너 위의 한·영 표면 코덱 | `codec/en.ENCodec`, `codec/ko.KoCodec` |
| `pkg/tangeul` | TANGEUL 이진 단일 진실(`.geul` = GEUL t002 DOC 하나, TOULMIN 코덱): 로드/저장, AST+prose 타일링 | `tangeul.Load`, `tangeul.Save` |
| `pkg/tangeul/registry` | TANGDOWN 패키지: 참조 경로의 종류 판정, 패키지 적재, 패키지 검사 | `registry.DiagnosePackage`, `registry.DiagnosePackageWith`, `registry.CheckPackage`, `registry.TangdownImports`, `registry.ReadDocument`, `registry.PackageDirs` |
| `pkg/custom` | Go 호스트 함수를 함수 계약으로 검사(`tangdown check custom`): 파싱, 등록, std/custom 대상 규칙. 진단은 tangstd `diagnostic.Diagnostic`, 코드는 [codes.yaml](pkg/custom/codes.yaml) | `custom.ParseDir`, `custom.CodeInfos` |
| `pkg/translatego` | `.geul`을 거치지 않는 직접 번역 경로(`.md` → `.go`)의 단일 진입점 | `translatego.Translate` |
| `pkg/check` | Yongol에서 생성한 CLI가 호출하는 호스트 함수 | |

## translatego — 직접 번역 경로

`pkg/translatego`는 `.md` 문서를 `.geul`을 거치지 않고 Go로 바로 옮기는 직접 경로의 단일 진입점이다. 장기적으로 정규 경로는 `.md → .geul → .go`이고, translatego는 그 사이에 `.md → .go`를 직접 잇는다.

`translatego.Translate(dirs, opts)`는 디렉터리마다(디렉터리 하나가 TANGDOWN 패키지 하나) 한국어·영어 문서(언어는 `## tangdown:` 섹션 머리로 정한다)를 `registry.CheckPackage`로 검사한다(파싱 TGP, 문서별 규칙, 패키지 규칙·참조 TGV·TGL). 오류 진단이 하나라도 있으면 생성하지 않고 오류 진단을 돌려준다. 오류가 없으면 `gen.CheckFuncs`로 Funcs를 검사하고, 패키지마다 `gen.GeneratePackage`로 생성한다. TANGDOWN 패키지 참조의 import 경로는 `registry.TangdownImports`만 정한다. 결과 파일은 문서마다 문서 옆의 `<문서 파일 이름>.go`, 패키지마다 `tangdown_helpers.go`이며, 쓰는 일은 호출자가 한다.

## 문서

- [TANGEUL.ko.md](../TANGEUL.ko.md) — 한국어 문법 레퍼런스
- [TANGEUL.en.md](../TANGEUL.en.md) — 영어 문법 레퍼런스
- [MANUAL.md](MANUAL.md) — AI 에이전트용 매뉴얼(영어)
- [DIAGNOSTICS.ko.md](../DIAGNOSTICS.ko.md) — 진단 코드표와 검증 규칙서
- [test/README.md](test/README.md) — 예제 문서와 검증 기록
- [pkg/tangeul/README.md](pkg/tangeul/README.md) — 이진 스트림 형식

## 시험

```bash
go test ./...
```

## 라이선스

MIT. [LICENSE](../LICENSE), [NOTICE](../NOTICE) 참조.
