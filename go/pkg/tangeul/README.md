# tangeul

TANGEUL은 `tangdown` 도구의 **바이너리 단일 진실 공급원(SSOT)**입니다. 마크다운(`.md`)을 언어에 독립적인 작은 `.geul` 파일로 변환합니다.
TOULMIN 코덱([문법](https://geul.org/grammar/toulmin/))을 따르는 GEUL DOC(t002) 하나가 들어갑니다. `ast`, `effects`, `gen`은 스트림을 처리하고 디코더는 이를 텍스트로 복원합니다. 이 경로에서는 `.md`를 언어별 코덱으로 읽고 씁니다.
`check`는 스트림 외에 `.md`나 문서 디렉터리도 검사합니다(MANUAL.md의 Commands 절).

```
 EN .md ──[EN codec]──┐                        ┌──[mode 1]── authored text verbatim (byte-identical)
                      ├──> .geul (SSOT) ───────┤
 KO .md ──[KO codec]──┘          │             └──[mode 2]── EN/KO normalized rendering
                                 ▼
                     tangdown loader: Load → doc.Doc{ AST, Source, Blocks }
                                 │
                  ┌──────────────┼──────────────┐
                  ▼              ▼              ▼
               validate       effects         gen      ← unchanged (consume *ast.Document)
```

## 설계

`ast`는 변경하지 않습니다. `validate`, `effects`, `gen`은 `*ast.Document`를 그대로 사용하며 일반 문장은 별도 컨테이너에 손실 없이 보관합니다.

```go
// tangeul/doc
type Doc struct {
    AST    *ast.Document // graph (existing toolchain input)
    Source []byte        // Source Text — authored bytes verbatim
    Blocks []Block       // stream-order tiling: prose spans + statement anchor spans
    Locale string        // authoring locale ("en"/"ko"/"")
}

type Block struct {
    Kind BlockKind // ProseBlock | StmtBlock | SectionBlock
    Span Span      // [Off, Off+Len) into Doc.Source
    Ref  StmtRef   // AST coordinate (SectionCode + variable-length index path) for a StmtBlock
}
```

`ast.Case`가 Requires, Nodes, Attacks, Execs를 별도 슬라이스에 담으므로 요소 순서는 `Blocks`가 기준입니다. `VerifyTiling`은 블록이 `Source`를 빈틈이나 겹침 없이 덮는지 확인하며 `Load`와 모든 인코더 출력에 적용됩니다.

Provides의 `StmtRef` 경로 `[epIdx, sk, si]`는 엔드포인트 본문을 가리킵니다. `sk`의 0은 Require, 1은 Run, 2는 Check, 3은 Exec(do 문)입니다. Run과 Check는 과거 스트림에서만 읽습니다. GEUL TOULMIN에 provides do 문을 담을 자리가 없어 slotKind 3을 거부합니다. `Save`나 `WriteDoc`을 호출하면 오류를 반환합니다.

Internal의 `StmtRef` 경로 `[inIdx, sk, si]`는 트리거 본문을 가리킵니다. `sk` 0은 쓰지 않으며 1 Run과 2 Check는 과거 스트림에서만 읽습니다. 3 Exec(do 문)도 스트림이 거부하므로 저장할 수 없습니다.

## 바이너리 형식

`.geul` 파일 하나는 TOULMIN 코덱을 쓰는 GEUL t002 문서 하나입니다.

```
DOC-1WORD/2WORD/4WORD   total length
  SPEC-VERSION          0x0001
  PROFILE               "tangeul-<codebook major>.<minor>"
  [DEFAULT-LANGUAGE]    authoring locale (en/ko)
BODY
  SOURCE                authored bytes verbatim + SPAN width
  records …             declaration order (NODE / LINK / TEXT / framing)
END
```

- 모든 레코드는 GEUL Edge(TAG WORD `000K KLLL LCCC CCCC`)입니다. TOULMIN 직접 코덱(`0x60`–`0x76`, 선언, ATTACKS, SUPERSEDES, RUN, DO, DO-ONCE, UNDO, CHECKING, ENTRY, TRIGGER)이나 GEUL ISSUER 형식 번호(`0xC000` 이상, SOURCE, TEXT, SECTION, CASE-BEGIN/END, PROSE, NAMESPACE, FUNC, FIELD, ALIAS, GROUP 및 나머지 관계)를 씁니다.
- 레코드와 참조 모두 Edge Id를 씁니다. LOCAL Reference 레코드(`0000 0LLL L100 0000`와 최소 워드의 id)를 내포하므로 id 폭을 선언하지 않습니다. SPAN 폭은 SOURCE에 선언합니다. `with`와 `grounded on`의 목록 길이에는 UNSIGNED-INTEGER 값을 내포합니다.
- 판정값과 한정자는 SIGNED-DECIMAL, 신뢰도 조건은 연산자 워드와 UNSIGNED-DECIMAL 백분율, 문자열은 UTF8-TEXT입니다.
- 과거 Free 영역의 `.tangeul` 형식(STREAM_HEADER, 16비트 TID, VFIX16, GATE16)은 폐기했으며 코드북 주 버전은 1입니다.

## 패키지 구성

| 패키지 | 역할 |
|---|---|
| `tangeul` | `Load`·`Save`로 `.geul`과 `doc.Doc`을 변환하고 `EqualIgnoringLine`으로 AST 비교 |
| `github.com/geul-org/gogeul/pkg/core` | 외부 GEUL t002 코어. TAG WORD·Length·ISSUER 레코드, DOC 결합과 분리, UTF-8·정수·소수 값, 폭을 선언한 ID |
| `github.com/geul-org/gogeul/pkg/toulmin` | 외부 TOULMIN 코덱. 코드표, 형식 번호 대응, VFix/Gate/Span과 NODE/LINK/control/TEXT/SOURCE 레코드 |
| `tangeul/codebook` | tangdown AST와 TOULMIN 코드의 역할, 수준, 확신도 연산자, 필드 타입, 실행 종류 대응 |
| `tangeul/stream` | Doc과 GEUL DOC 간 직렬화, HEAD, Writer/Reader, Edge Id 발급·해석, 순서 보존 |
| `tangeul/doc` | `Doc` 컨테이너와 `VerifyTiling`, 언어별 `Codec` 인터페이스, `Register/LookupCodec` |

언어별 코덱은 영어 `codec/en`(`ENCodec.Encode`와 `.RenderStmt`), 한국어 `codec/ko`(`KoCodec`)이며 CLI가 `pkg/check/register_codecs.go`에서 연결합니다.

## 주요 API

| 기호 | 시그니처 | 용도 |
|---|---|---|
| `tangeul.Load` | `Load(path string) (*doc.Doc, error)` | 확장자 확인, `stream.ReadDoc`, `VerifyTiling` 순으로 `.geul`을 읽고 `AST.Path` 기록 |
| `tangeul.Save` | `Save(d *doc.Doc, path string) error` | `Doc`을 `.geul` 파일에 `0644` 권한으로 저장 |
| `tangeul.EqualIgnoringLine` | `EqualIgnoringLine(a, b *ast.Document) bool` | 스트림에 없는 원문 줄 번호 `Line`을 제외하고 AST 비교. 코덱 왕복 검사에서도 사용 |
| `doc.RegisterCodec` / `doc.LookupCodec` | — | 언어별 `Codec` 등록과 조회 |
| `doc.VerifyTiling` | `VerifyTiling(d *doc.Doc) error` | 블록 배치 무결성 검사 |

## 디코딩 모드

- **모드 1(원문)** — `Source` 바이트를 그대로 출력하므로 `decode` 결과가 원본 `.md`와 바이트 단위로 같습니다.
- **모드 2(재생성)** — `decode --locale en|ko`는 대상 언어 코덱으로 `StmtBlock`과 `SectionBlock`을 다시 쓰고 `ProseBlock`을 그대로 복원합니다.

## 검증(단계 008)

- **1단계 기준 파일**(`testdata/{transfer,access}.geul`)은 인코더 구현 전에 일반 문장 범위를 임시 값으로 두고 직접 조립했습니다. AST·validate·effects·gen의 동등성을 검사합니다. `Test*Parity`는 스트림이 저장할 수 없는 provides do 문을 뺀 판정 전용 자료에서 `Line`을 제외하고 `Load(golden).AST == parser.Parse(.md)`인지 확인합니다. `TANGEUL_UPDATE=1`로 기준 파일을 다시 생성합니다.
- **2단계 교차 검사**(`TestEncoderGoldenXCheck`)는 tangdown-en 인코더 출력과 1단계 기준 파일의 AST(`Line` 제외), 문장·절 블록 순서(`StmtRef` 좌표)를 비교합니다. 일반 문장의 범위는 임시 값과 실제 값이 다르므로 바이트 일치는 인코더 자체 출력에 대한 모드 1의 CLI 종단 간 시험(`pkg/check`의 `TestEncodeDecodeEN`)에서 확인합니다.
