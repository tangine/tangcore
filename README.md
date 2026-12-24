# tangcore

[![version](https://img.shields.io/badge/version-v1.0.2-blue)](https://github.com/tangine/tangcore/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow)](https://opensource.org/licenses/MIT)

TANGEUL은 [tangine](https://github.com/tangine/tangine) 규칙 엔진으로 컴파일하는 마크다운 정책 언어입니다. `tangdown:Cases` 블록은 툴민 그래프가 되어 판정을 담당합니다. 엔드포인트나 트리거 본문에서 사안별 조건을 따르는 `do` 문을 순서대로 실행합니다.

[TANGDOWN CLI](https://github.com/tangine/tangdown)는 별도 저장소의 용골 명세에서 생성합니다. 이 저장소에는 언어별 TANGEUL 도구와 공통 문법·진단 자료가 있습니다. 각 언어 폴더의 README에 설치와 사용법, API를 설명합니다.

> [!IMPORTANT]
> **애플리케이션이 답해야 할 질문부터 정하세요.** “이 파일은 규칙을 하나라도 위반하는가?”를 상위 사안으로 삼을 수 있습니다. 독립된 이유마다 하위 사안을 두고 반박과 예외는 해당 사안에 명시합니다.
>
> 반복문이나 콜백, 새 문법을 추가하기 전에 기존 사안을 조합해 답할 수 있는지 살펴보세요. 업무가 각 항목에 대해 동작을 수행할 때는 `for each`를 사용합니다.
>
> [에이전트를 위한 실습](go/MANUAL.md#design-a-judgment-from-the-top-down)

## Go로 시작하기

새 상위 디렉터리에서 Go 1.27.5를 사용합니다. 워크스페이스는 로컬 엔진을 선택합니다.

```sh
git clone https://github.com/tangine/tangine.git
git clone https://github.com/tangine/tangstd.git
git clone https://github.com/tangine/tangast.git
git clone https://github.com/tangine/tangcore.git
go work init ./tangine/go ./tangstd/go ./tangast/go ./tangcore/go ./tangcore/go/pkg/gen/testdata/funcsmod
cd tangcore/go
go test ./pkg/parser -run '^TestParseSource$'
```

생성기 시험에서는 별도 Go 모듈인 `testdata/funcsmod`를 불러옵니다. 상위 디렉터리에 이미 `go.work`가 있다면 초기화 명령 대신 같은 경로 목록으로 `go work use`를 실행합니다. 검사 중에는 `GOWORK=off`를 해제합니다.

전체 Go 시험은 형제 저장소 [TANGDOWN CLI 빌드 절차](https://github.com/tangine/tangdown#빌드)에 따라 `tangdown/artifacts/tangdown`를 먼저 만든 뒤 `tangcore/go`에서 실행합니다.

```sh
go test ./...
go vet ./...
```

같은 모듈에서 다음 예제를 실행합니다.

```go
package main

import (
    "fmt"
    "github.com/tangine/tangcore/go/pkg/parser"
)

func main() {
    src := "## tangdown:Subject\n- this document is `t` of `p`\n\n## tangdown:Cases\n- in case of `c`\n"
    doc, err := parser.ParseSource(src, "demo.md")
    if err != nil { panic(err) }
    fmt.Println(doc.Subject, len(doc.Cases)) // t 1
}
```

이 예제는 선언을 파싱합니다. 실행 코드를 생성하기 전에 검사기를 사용하세요. [Go 매뉴얼](go/MANUAL.md)에서 전체 사안과 업무를 다룹니다. Go CLI는 [tangdown](https://github.com/tangine/tangdown)에 있습니다.

## 언어별 구현

| 언어 | 폴더 | 구성 |
|---|---|---|
| Go | [go/](go/) | 기준 구현. 파서, 검사기, 평가기, Go 코드 생성기, 한·영 코덱, `.geul` 바이너리 스트림과 `pkg/check` 호스트 함수. [README](go/README.md) · [한국어](go/README.ko.md) · [MANUAL](go/MANUAL.md) |
| TypeScript | [ts/](ts/) | 마크다운용 `tangdown gen`과 `tangdown check custom`을 제공합니다. TypeScript 컴파일러 API로 규칙과 동작의 tangine/ts 계약을 검사합니다. 진입점은 package.json의 `bin`인 `tangdown`입니다. [README](ts/README.md) · [한국어](ts/README.ko.md) |
| Python | [py/](py/) | `tangdown gen`과 `tangdown check custom`을 제공합니다. `ast`로 규칙과 동작의 tangine/py 계약을 검사합니다. 진입점은 `python -m tangdown`입니다. [README](py/README.md) · [한국어](py/README.ko.md) |
| C | [c/](c/) | `tangdown gen`과 `tangdown check custom`을 제공합니다. 전용 파서로 규칙과 동작의 tangine/c 계약을 검사합니다. `make` 후 `build/tangdown`로 실행합니다. [README](c/README.md) · [한국어](c/README.ko.md) |
| Rust | [rust/](rust/) | `tangdown gen`과 `tangdown check custom`을 제공합니다. `syn`으로 규칙과 동작의 tangine/rust 계약을 검사합니다. 진입점은 cargo 바이너리 `tangdown`입니다. [README](rust/README.md) · [한국어](rust/README.ko.md) |

## 공통 참고 자료

- [TANGEUL.en.md](TANGEUL.en.md) 영어 문법
- [TANGEUL.ko.md](TANGEUL.ko.md) 한국어 문법
- [DIAGNOSTICS.ko.md](DIAGNOSTICS.ko.md) 진단 코드와 검증 규칙집

## 관련 프로젝트

- [tangine](https://github.com/tangine/tangine) TANGEUL의 컴파일 대상인 규칙 엔진
- [tangstd](https://github.com/tangine/tangstd) TANGDOWN 문서용 표준 호스트 함수(rule, do)

## 기여자

[박준우](https://github.com/park-jun-woo)가 설계와 개발을 이끌고 [OpenAI Codex](https://github.com/codex)와 Claude가 구현과 문서 작성에 참여했습니다.

## 라이선스

MIT. [LICENSE](LICENSE)와 [NOTICE](NOTICE)를 참조하세요.
