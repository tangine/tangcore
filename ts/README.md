# tangdown (TypeScript) — `gen`, `check custom`

Go `tangdown check custom`의 TypeScript판이다. TypeScript 호스트 함수(rule, do)가
tangine/ts 함수 계약대로 쓰였는지 검사한다. 쓰임은 둘이다. tangstd/ts를
검사하고, 사용자의 custom 함수를 검사한다.

소스는 TypeScript 컴파일러 API(`createSourceFile`, 그리고 lib도 모듈 해석도
없는 program의 구문 진단)로 읽기만 한다. 검사 대상을 빌드하거나 import하거나
실행하지 않는다.

## 설치

```sh
cd ts
npm ci          # tangine is taken from ../../tangine/ts (a local path dependency)
npm run build   # tsc → dist/
npm link        # optional: puts the `tangdown` command on PATH
```

Node.js 22로 시험했다. `parseUsage`를 tangine/ts에서 가져오므로 tangine/ts가
빌드되어(`dist/`) 있어야 한다.

## TypeScript 생성

```sh
tangdown gen rules.tangdown.md -t ts -o generated/rules.ts
tangdown gen ./documents -o ./generated
```

`gen`은 Go를 실행하지 않는다. 단일 파일은 `-o`를 생략하면 stdout으로 출력한다. 폴더에서는 바로 아래의 `*.tangdown.md`를 모두 검사한 다음 문서마다 `.ts`를 하나씩 쓴다. 생성된 모듈에는 `tangine`과 참조 절에서 지정한 패키지가 필요하다. 참조 패키지는 `Funcs`를 내보내야 한다.

같은 폴더의 문서는 하나의 패키지를 선언하며 주제·규칙·사안·업무 이름은 각각 중복될 수 없다. 폴더 전체를 생성하면 다른 문서의 규칙과 사안을 사용할 수 있다. 업무 조건과 내부 타이머 종료 조건에도 다른 문서의 사안을 쓸 수 있다. 규칙이 사용하는 참조 별칭과 정의는 그 규칙을 선언한 문서를 따른다. 사안의 필수 항목은 설명으로 남기며 업무의 필수 항목은 실행 중 검사한다.

사안을 평가하면 그 이름으로 판정 기록이 남는다. 입력 인자에서 `판정["승인"]`은 `맥락["judgments"]["승인"]`을 읽고 `판정["승인"]["verdict"]`와 `판정["승인"]["results"]`는 각각 최종 판정값과 결론 한 건의 상세 정보을 읽는다. 참조만으로 사안을 실행하지 않는다. 반복 항목의 기록은 해당 항목 안에서만 보인다. `judgments`는 출력 경로나 반복 변수로 사용할 수 없다.

- `cases["판정"](ctx, local)`은 `[verdict, evidence]`를 반환한다. 모든 규칙은 공격 경로로 하나의 일반 규칙 결론에 도달해야 한다. 번호 목록 앞에서 `- 순환 가능하다.`, `- 알파는 1.5이다.`, `- 지수는 2이다.`를 각각 한 번까지 선언할 수 있다. `local`은 패키지 별칭 없는 함수의 `Registry`다.
- `await provides["검증"](ctx, local)`은 업무를 순서대로 실행한다. 반복마다 부모를 읽는 새 맥락을 쓰며 `한 번만`은 바깥 맥락과 중첩 인덱스별로 성공한 호출만 기억한다.
- `internal`은 선언 순서대로 이벤트와 타이머를 담는다. 이벤트 연결은 호출자가 맡는다. `await internal[i].run(ctx, local)`으로 실행하며 타이머는 세 번째 인수로 `AbortSignal`을 받을 수 있다. 매 틱 전에 종료 사안을 검사하며 한 틱의 오류는 다음 틱을 막지 않는다. 간격은 1~2147483647 정수 밀리초만 지원한다.
- 한국어와 영어의 일반·반박·예외, 공격과 배제, 로컬 사안 조합, 모든·하나라도, 업무 반복, 내부 이벤트와 타이머를 지원한다. 다른 TANGDOWN 패키지의 사안, 파일·구조체·타입 변환 정의, 근거절, 보고 수준, 이전 `using` 구문, 시각 예약은 지원하지 않는다. 호스트 함수의 존재와 종류는 생성물 실행 시 확인한다. Go의 전체 문서 검사와 효과 요약을 제공하지 않는다.

사안의 번호 목록 앞에 `- 알파는 맥락["조정"]["알파"] 이다.`, `- 지수는 맥락["지수"] 이다.`처럼 쓸 수 있다. 각 속성은 상수와 맥락 참조 중 하나로 한 번만 선언한다. 생략하면 1이다. 앞 사안의 판정을 활용하려면 업무에서 판정을 유한한 양수로 변환해 맥락에 저장한다. 평가를 시작할 때 값을 읽고 순환 중에는 고정한다. 참조한 값이 없거나 유한한 양수가 아니면 평가 오류다.

## 사용

```sh
tangdown check custom [PATH]          # PATH defaults to "."
node dist/bin.js check custom [PATH]
```

PATH는 폴더다. 그 아래에서 `.ts` 파일이 있는 폴더 하나가 패키지 하나다.
패키지 안에서 `*.d.ts`와 `*.test.ts`는 tangine의 `registryCheck`처럼 건너뛴다.
숨은 항목과 `node_modules`도 건너뛴다.

진단은 stdout에 한 줄에 하나씩 찍는다. 파일, 줄, 열, 코드, 메시지 순으로
정렬하고 마지막에 개수 줄을 찍는다.

```
file:line:col: CODE [level]: message
check N, lint M
```

줄과 열은 1부터 세고, 열은 바이트(UTF-8)로 센다. 읽지 못한 파일이나
폴더(TSP-001)는 위치가 없어서 Go처럼 `path:0:0`으로 찍는다. 종료 코드는 Go와
같다.

| 종료 | 경우 |
|---|---|
| 0 | check 진단이 없다. lint만 있어도 0이다. |
| 1 | check 진단이 있거나, PATH가 없거나 폴더가 아니다. stderr에 `PATH: N check diagnostics`, `PATH: not a folder`, 또는 Node의 `ENOENT: …` 메시지가 나온다. |
| 2 | 사용법 오류: PATH가 둘 이상, 모르는 플래그, 모르는 명령. stderr에 `Error: …`와 사용법이 나온다. |
| 3 | 내부 오류(tangdown 버그). |

### std와 custom

플래그는 없다. PATH 또는 그 위에서 가장 가까운 `package.json`이 정한다.
`name`이 `tangstd`면 **std**, 그 밖에는(파일이 없거나, 못 읽거나, name이
없어도) **custom**이다. 메시지의 패키지 경로는 그 name에 `package.json` 아래
폴더를 붙인 것이다(예: `tangstd/expression`).

## 규칙

코드는 모두 단일 출처인 `../go/pkg/custom/codes.yaml`에서 온다.
`tests/codes.test.ts`가 여기서 내는 코드마다 그 파일에 같은 이름의 살아 있는
코드로 있는지 확인한다.

| 코드 | 수준 | TypeScript에서 검사하는 것 | 대상 |
|---|---|---|---|
| TSP-001 | check | 폴더나 `.ts` 파일을 읽지 못한다. 나머지는 계속 읽는다. | 공통 |
| TSP-002 | check | `.ts` 파일에 구문 오류가 있다. 오류마다 바이트 열 위치로 낸다. 그 파일은 빠진다. | 공통 |
| TSV-006 | check | 한 파일에서 최상위 이름(본문 있는 함수, 클래스, enum, 변수)을 두 번 선언하거나, export한 이름을 한 패키지의 두 파일에서 선언한다. 뒤에 나온 곳에 처음 위치와 함께 낸다. | 공통 |
| TSV-007 | check | `Funcs`를 정적으로 읽을 수 없다. `export const Funcs: Registry = { ... }`(Registry는 `tangine`)여야 한다. 키는 이름이나 문자열 리터럴, 값은 `{ fn: Name, kind: FuncKind.Rule \| FuncKind.Do, usage: "..." }`이어야 한다. 펼침(spread)과 다른 필드는 안 되고, `kind`는 읽을 수 있어야 하며, `usage`는 문자열이나 템플릿 리터럴(또는 그것에 묶인 `const`, 빼도 된다)이어야 한다. `Funcs` 자체나 키를 읽지 못하면 그 패키지의 TSV-010은 내지 않는다. | 공통 |
| TSV-008 | check | `Funcs` 항목이 자기 패키지의 export된 rule·do 함수가 아니다. fn 없음, 이름이 아닌 fn, 함수 이름과 다른 키(`import { X as Y }`도 포함), 이 패키지에 선언되지 않은 함수(Funcs 파일에 있거나 같은 폴더 파일에서 상대 경로로 import해야 한다), export되지 않은 함수, 제네릭, value 꼴(`unknown`/`any` 반환), 그 밖의 시그니처, 시그니처와 맞지 않는 `kind`를 잡는다. | 공통 |
| TSV-009 | check | tangine `parseUsage`가 usage를 거부한다(kebab-case 이름, `"*"`는 혼자서만, `in`/`out` 절만). `out:`이 있는 rule도 낸다. | 공통 |
| TSV-010 | check | rule·do 시그니처인 export 최상위 함수가 자기 패키지 `Funcs`의 키가 아니다(`Funcs`가 없는 패키지 포함). | 공통 |
| TSV-011 | check | custom 코드가 DB·네트워크·프로세스·파일 라이브러리를 import한다: `fs`, `child_process`, `cluster`, `net`, `tls`, `dgram`, `dns`, `http`, `https`, `http2`, `sqlite`(`node:` 유무, 하위 경로 포함), DB 드라이버, `axios`, `node-fetch`, `undici`, `@grpc/grpc-js`, `nodemailer`, `redis`, `ioredis`, `@aws-sdk/*`, `aws-sdk`. `import`, `export … from`, `import x = require()`, 리터럴 인자의 동적 `import()`와 `require()`를 모두 센다. | custom |
| TSV-012 | check | tangstd 코드가 DB 드라이버를 import한다(tangstd/ts `tests/no-db.test.ts`의 목록): `pg`, `pg-pool`, `postgres`, `mysql`, `mysql2`, `sqlite3`, `better-sqlite3`, `node:sqlite`. 같은 실행에서 읽은 패키지를 거쳐 닿는 import도 import 사슬을 메시지에 넣어 낸다. 상대 import는 그 폴더로 푼다. | std |
| TSV-013 | check | tangstd의 `interface.yaml`이 DB 계약을 선언한다. Go와 같은 표시를 쓴다: `query:` 포트, `canonical_ddl`/`canonical_queries`, DDL, SQL 문, `postgres`. | std |

rule은 `function f(ctx: Context, specs: Specs): [number, unknown]`이다.
tangine/ts처럼 `[boolean, unknown]`과 `[number | boolean, unknown]`도 받는다.
do는 `function f(ctx: Context, specs: Specs): void` 또는
`async function f(…): Promise<void>`이다. `Context`와 `Specs`는 `tangine`에서
이름 import(별칭 가능)나 namespace import(`t.Context`)로 와야 한다. 매개변수
이름은 자유다.

## Go와 다른 점

- **내지 않는 코드.**
  - TSP-003, TSP-004, TSV-002는 yongol specs 배치 규칙이고 yongol은 Go만 쓴다.
  - TSP-005(go 도구가 무시하는 `_` 이름)는 해당하지 않는다. TypeScript는 그런 파일도 그대로 읽는다.
  - TSP-006(Go 패키지 이름이 될 수 없는 폴더 이름)은 해당하지 않는다. TypeScript는 어떤 폴더 이름도 import할 수 있다.
  - TSV-001(package 절)과 TSV-003(`package main`)은 해당하지 않는다. TypeScript에는 둘 다 없다.
  - TSV-004와 TSV-005는 은퇴했다.
- **codes.yaml 예시는 Go다.** 시험은 코드마다 `tests/testdata/` 아래 TypeScript 예시를 쓴다.
- **패키지.** 패키지는 `.ts` 파일이 있는 폴더다. 한 폴더의 파일들은 export한 이름을 공유하고, export하지 않은 이름은 파일마다 따로다.
- **Registry 항목.** tangine/ts처럼 항목이 `kind`를 적는다. Go는 시그니처로만 kind를 정한다. 시그니처와 맞지 않는 `kind`는 TSV-008이다.
- **value 꼴.** tangine/ts에는 value 꼴이 없다. `unknown`이나 `any`를 돌려주는 함수를 그 대응으로 보고 value 꼴 메시지를 낸다.
- **I/O 규칙(TSV-011)**은 Go import 목록의 TypeScript 대응이다. 전역 `fetch`는 import가 아니라서 잡지 않는다. 예외 파일은 없다. Go는 `yongl import` 생성 파일을 빼지만 yongol은 Go만 생성한다.
- **std 표시**는 `package.json`의 name이다. Go는 `go.mod` 모듈 경로를 쓴다.

## 시험

```sh
npx vitest run
```

시험은 `~/6-github/tangine/tangstd/ts`도 검사해 진단이 없기를 기대한다. 그 폴더가
없으면 그 시험은 건너뛴다.

## 라이선스

MIT. [LICENSE](../LICENSE) 참고.
