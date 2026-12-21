# tangdown (Python) — `gen`, `check custom`

## Python 코드 생성

```sh
python -m tangdown gen ./policies -t py -o ./generated
```

한 폴더의 한글·영문 Markdown 문서를 읽어 패키지 하나를 `<패키지명>_tangdown.py`로 생성한다. `-o`에 Python 파일을 직접 지정할 수도 있다. Go 도구 없이 동작한다. 표준 함수 참조를 사용하면 tangstd/py가 필요하다.

생성된 `Program(host)`에 로컬 함수 이름과 호출 가능한 객체의 사전을 넘긴다. 외부 패키지의 함수와 사안은 `경로.이름`으로 주입한다. `checking_사안명(ctx)`은 판정값과 근거를 반환한다. `업무명(ctx)`은 선언 순서대로 실행한다. 이름의 공백은 밑줄로 바꾼다.

`모든`과 `하나라도`는 원소마다 판정한다. `각 … 에 대하여`는 업무에서만 가능하다. 반복 안의 맥락 쓰기와 판정 캐시는 한 원소 안에서만 공유한다. `한 번만`은 반복 위치별로 기록한다. 내부 이벤트는 `on_이벤트명`으로 호출하고 `tick_N`은 주기마다 종료 사안을 확인하는 동기 실행 함수다. 호출자가 시작하며 오류는 예외로 전달한다.

생성기는 Markdown을 받는다. GEUL 입력과 보고 레벨은 지원하지 않는다. 외부 패키지의 호스트와 생성자 연결은 호출자가 제공한다.

## 호스트 검사

Go `tangdown check custom`의 Python 포트다. Python으로 쓴 host 함수(rule·do)가
tangine/py 함수 계약대로 쓰였는지 검사한다. tangstd/py 검사와 사용자 커스텀
함수 검사에 쓴다.

소스는 표준 `ast`로 읽기만 한다. 검사하는 코드를 import·빌드·실행하지 않는다.

## 설치

```sh
pip install ./py   # from the tangdown repository; tangine is taken from ../../tangine/py
```

설치하지 않으려면 이 폴더에서 `PYTHONPATH=src:../../tangine/py/src`로 돌린다.
Python 3.11 이상(`tomllib`), tangine/py, PyYAML이 필요하다.

## 사용

```sh
python -m tangdown check custom [PATH]   # PATH defaults to "."
```

PATH는 폴더다. 그 아래에서 `.py` 파일이 있는 폴더 하나가 패키지 하나다.
패키지 안의 `test_*.py`와 `conftest.py`는 읽지 않는다(tangine `Registry.check`와
같다). 숨은 항목과 `__pycache__`도 읽지 않는다.

진단은 한 줄에 하나씩 stdout에 찍는다. 파일·줄·열·코드·메시지 순으로 정렬하고,
맨 끝에 개수 줄을 붙인다.

```
file:line:col: CODE [level]: message
check N, lint M
```

줄과 열은 1부터 센다. 열은 바이트 단위다. 종료 코드는 Go와 같다.

| 종료 | 경우 |
|---|---|
| 0 | check 진단 없음(lint만 있어도 0) |
| 1 | check 진단이 있거나, PATH가 없거나 폴더가 아님. stderr에 `PATH: N check diagnostics`, `PATH: not a folder`, `stat PATH: …` |
| 2 | 사용법 오류(PATH 둘 이상, 모르는 플래그나 명령). stderr에 `Error: …`와 사용법 |
| 3 | 내부 오류(tangdown 버그) |

### std와 custom

플래그 없이 PATH나 그 위에서 가장 가까운 `pyproject.toml`로 정한다.
`[project] name`을 PEP 503 방식으로 정규화해 `tangstd`이면 **std**다.
그 밖에는 모두 **custom**이다(매니페스트가 없거나 읽을 수 없을 때 포함).

## 규칙

코드의 단일 출처는 `../go/pkg/custom/codes.yaml`이다. 여기서 내는 코드가 그
파일의 살아 있는 코드이고 이름도 같은지 `tests/test_codes.py`가 확인한다.

| 코드 | 수준 | Python에서 보는 것 | 대상 |
|---|---|---|---|
| TSP-001 | check | 폴더나 `.py` 파일을 읽을 수 없다. 나머지는 계속 읽는다. | 공통 |
| TSP-002 | check | `ast.parse` 문법 오류. 파일마다 첫 오류 하나를 바이트 열로 낸다. 그 파일은 검사에서 빠진다. | 공통 |
| TSP-006 | check | Python 식별자가 아니거나 예약어인 폴더 이름(`pay-old`, `class`). 그 아래 어딘가에 `.py`가 있을 때만 낸다. 그 파일들은 패키지로 import할 수 없으므로 읽지 않는다. `.py`가 없는 폴더(`*.egg-info` 등)는 무시한다. | 공통 |
| TSV-006 | check | 한 모듈에서 모듈 수준 이름(`def`, `class`, 대입)이 두 번 묶였다. `_`와 `@overload` def는 되풀이해도 된다. 패키지 안에서 두 번째로 나온 `Funcs`도 낸다. | 공통 |
| TSV-007 | check | `Funcs`를 정적으로 읽을 수 없다. 꼴은 `Funcs = Registry({...})`이어야 한다. `Registry`는 `tangine`의 것이면 별칭은 상관없다. 키는 문자열 리터럴, 값은 키워드만 쓴 `FuncEntry(fn=name, usage="...")`이다. usage는 리터럴이어야 하고 생략해도 된다. 키를 두 번 쓴 경우도 낸다. 호출이나 키를 읽지 못하면 그 패키지에는 TSV-010을 내지 않는다. | 공통 |
| TSV-008 | check | `Funcs` 항목이 자기 패키지의 rule·do 함수가 아니다. 다음을 모두 낸다.<br>• `fn`이 없다.<br>• `fn`이 이름이 아니다.<br>• 이름이 키의 snake_case가 아니다(`"IsPaid"` → `is_paid`).<br>• 이 패키지에 선언된 함수가 아니다(Funcs 모듈에 정의됐거나 패키지 모듈에서 import한 것이어야 한다).<br>• 비공개(`_x`)다.<br>• 제네릭, `async`, `*args`, `**kwargs`, 키워드 전용 매개변수가 있다.<br>• 그 밖의 시그니처다.<br>value 꼴 `-> tuple[Any, Exception]`은 폐기 안내를 따로 낸다. | 공통 |
| TSV-009 | check | `tangine.parse_usage`가 거부하는 usage. 이름은 kebab-case, `"*"`는 혼자서 `in:`에만, 형은 Go 형 식, 절은 `in`/`out`만 쓸 수 있다. `out:`이 있는 rule도 낸다. | 공통 |
| TSV-010 | check | rule·do 시그니처를 가진 공개 모듈 수준 함수가 그 패키지의 `Funcs`에 없다. | 공통 |
| TSV-011 | check | custom 코드가 I/O를 한다. 다음을 낸다.<br>• DB·네트워크·프로세스·파일 도구·클라우드 라이브러리 import. `import`와 `from … import` 모두, 함수 안 import도 포함한다.<br>• 파일·프로세스 함수 호출(`open`, `os.remove`, `os.path.exists`, `pathlib.Path`, `os.system` 등). 별칭으로 불러도 낸다.<br>• `from os import *`. | custom |
| TSV-012 | check | tangstd 코드가 SQL DB 모듈을 import한다. 목록은 tangstd/py `tests/test_no_db.py`와 같다: `sqlite3`, `sqlalchemy`, `psycopg`, `psycopg2`, `psycopg_pool`, `asyncpg`, `pg8000`. 같은 실행에서 읽은 패키지를 거쳐 닿는 import도 사슬과 함께 낸다. 상대 import도 풀어서 본다. | std |
| TSV-013 | check | tangstd `interface.yaml`이 DB 계약을 선언한다. 표지는 Go와 같다: `query:` 포트, `canonical_ddl`/`canonical_queries`, DDL, SQL 문, `postgres`. | std |

rule은 `def f(ctx: Context, specs: Specs) -> tuple[float, Any]`이다. 옛 꼴
`tuple[bool, Any]`도 받지만 폐기 예정이다. do는
`def f(ctx: Context, specs: Specs) -> None`이다. `Context`와 `Specs`는
`tangine`에서 와야 하고, `Any`와 `Tuple`은 `typing`의 것을 써도 된다.
매개변수 이름은 자유이고 문자열 주석도 풀어서 본다.

## Go와 다른 점

- **내지 않는 코드가 있다.**
  - TSP-003, TSP-004, TSV-002는 yongol specs 배치 규칙인데, yongol은 Go만 쓴다.
  - TSP-005(go 도구가 무시하는 `_` 이름)는 해당하지 않는다. Python에서 `_`는 비공개라는 표시일 뿐이다.
  - TSV-001(package 절)과 TSV-003(`package main`)은 Python에 없는 개념이다.
  - TSV-004와 TSV-005는 폐기된 코드다.
- **codes.yaml 예시는 Go 코드다.** 시험은 코드마다 Python 예를 따로 쓴다.
- **패키지는 `.py`가 있는 폴더다.** 이름은 점 경로이고, `__init__.py`가 있는 폴더를 따라 위로 올라가며 붙인다(예: `tangstd.expression`).
- **중복(TSV-006)은 모듈 단위로 본다.** Python은 모듈마다 이름 공간이 따로라서, 한 패키지의 두 모듈에 같은 이름이 있어도 된다. `Funcs`만 패키지 전체에서 본다.
- **키와 `fn` 이름이 다르다.** tangine/py처럼 키는 Go 이름이고 `fn`은 그 snake_case다. Go에서는 둘이 같은 이름이다.
- **문법 오류(TSP-002)는 파일마다 하나다.** `ast`가 첫 오류에서 멈추기 때문이다.
- **I/O 규칙(TSV-011)**
  - Go의 import 목록과 `os` 파일 함수를 Python에 맞게 옮겼다. 내장 `open`, `io.open`, `pathlib.Path`, `os.path` 확인 함수, `os`의 프로세스 함수도 본다.
  - 빼 주는 파일이 없다. Go는 `yongl import`가 생성한 파일을 빼 주지만, yongol은 Go만 생성한다.
- **std 표지가 다르다.** Go는 `go.mod`의 모듈 경로를 보고, 여기서는 `pyproject.toml`의 프로젝트 이름을 본다.

## 시험

```sh
~/venv/geul/bin/python3 -I -m pytest -q
```

시험은 `~/6-github/tangine/tangstd/py`도 검사해 진단이 0개인지 확인한다.
그 폴더가 없으면 이 시험은 건너뛴다.

## 라이선스

MIT. [LICENSE](../LICENSE)를 본다.

### 사안 속성

번호 목록 앞에서 `- 순환 가능하다.`, `- 알파는 1.5이다.`, `- 지수는 2이다.`를 각각 한 번까지 순서 없이 선언한다. 기본값은 비순환, 알파 1, 지수 1이다. 두 수는 유한한 양의 십진수로 비순환 사안에도 적용된다. 순환은 하나의 일반 결론에 도달하는 반박에만 허용한다.

사안의 번호 목록 앞에 `- 알파는 맥락["조정"]["알파"] 이다.`, `- 지수는 맥락["지수"] 이다.`처럼 쓸 수 있다. 각 속성은 상수와 맥락 참조 중 하나로 한 번만 선언한다. 생략하면 1이다. 앞 사안의 판정을 활용하려면 업무에서 판정을 유한한 양수로 변환해 맥락에 저장한다. 평가를 시작할 때 값을 읽고 순환 중에는 고정한다. 참조한 값이 없거나 유한한 양수가 아니면 평가 오류다.
