## tangdown:주제

- 이 문서는 `check` 의 `DocumentChecks` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다
- `ground` 는 `internal/ground` 에서 참조한다

## tangdown:규칙

- `declared present` 는 {value: 맥락["declared"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `clock absent` 는 {value: 맥락["clock"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `structure present` 는 {value: 맥락["structure"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `list present` 는 {value: 맥락["list"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `presumption` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `no errors` 는 {value: 맥락["errors"], target: 0} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `standard present` 는 {value: 맥락["standard"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `using absent` 는 {value: 맥락["using"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `checking present` 는 {value: 맥락["checking"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `declared absent` 는 {value: 맥락["declared"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `using present` 는 {value: 맥락["using"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `arguments above 0` 은 {value: 맥락["arguments"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `terms above 0` 은 {value: 맥락["terms"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `grounds above 0` 은 {value: 맥락["grounds"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `duration absent` 는 {value: 맥락["duration"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `nonpositive interval` 는 {value: 맥락["length"], target: 0} 을 기준으로 하는 `expression`.`IsNotGreaterThan` 쓰는 규칙이다
- `clock present` 는 {value: 맥락["clock"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `defined absent` 는 {value: 맥락["defined"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `constant present` 는 {value: 맥락["constant"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `reference absent` 는 {value: 맥락["reference"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `list absent` 는 {value: 맥락["list"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `fileSpec present` 는 {value: 맥락["fileSpec"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `third level` 는 {value: 맥락["depth"], target: 3} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `arrayParent absent` 는 {value: 맥락["arrayParent"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `object absent` 는 {value: 맥락["object"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `depth above 2` 는 {value: 맥락["depth"], target: 2} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `reserved name` 는 {value: 맥락["package"], list: ["_", "main"]} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `trigger already used` 는 {value: 맥락["triggers"], key: 맥락["trigger"]} 을 기준으로 하는 `expression`.`HasKey` 쓰는 규칙이다
- `unsupported extension` 는 {value: 맥락["extension"], list: [".md", ".geul"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `known absent` 는 {value: 맥락["known"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `name empty` 는 {value: 맥락["name"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `alias provided` 는 {value: 맥락["alias"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `undo present` 는 {value: 맥락["undo"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `armed present` 는 {value: 맥락["armed"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `checking absent` 는 {value: 맥락["checking"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `absolute present` 는 {value: 맥락["absolute"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `path provided` 는 {value: 맥락["path"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `names repeated` 는 {list: 맥락["names"]} 을 기준으로 하는 `expression`.`HasDuplicates` 쓰는 규칙이다
- `seen present` 는 {value: 맥락["seen"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `doAction present` 는 {value: 맥락["doAction"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `once present` 는 {value: 맥락["once"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `periodic absent` 는 {value: 맥락["periodic"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `stub present` 는 {value: 맥락["stub"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `host absent` 는 {value: 맥락["host"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `host present` 는 {value: 맥락["host"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `exported absent` 는 {value: 맥락["exported"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `registered present` 는 {value: 맥락["registered"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `key mismatch` 는 {value: 맥락["key"], target: 맥락["function"]} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `generic present` 는 {value: 맥락["generic"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `value signature` 는 {value: 맥락["signature"], target: 맥락["deprecated"]} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `reason provided` 는 {value: 맥락["reason"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `problem provided` 는 {value: 맥락["problem"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `utf8 absent` 는 {value: 맥락["utf8"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `control present` 는 {value: 맥락["control"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `trim changes name` 는 {value: 맥락["name"], target: 맥락["trimmed"]} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `consecutive present` 는 {value: 맥락["consecutive"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `helper name` 는 {value: 맥락["file"], target: 맥락["helper"]} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `ignored file` 는 {value: 맥락["file"], pattern: "^[_.]"} 을 기준으로 하는 `expression`.`MatchesPattern` 쓰는 규칙이다
- `test file` 는 {value: 맥락["stem"], pattern: "_test$"} 을 기준으로 하는 `expression`.`MatchesPattern` 쓰는 규칙이다
- `platform present` 는 {value: 맥락["platform"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `fields present` 는 {value: 맥락["fields"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `strings present` 는 {value: 맥락["strings"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `load present` 는 {value: 맥락["load"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `filePath present` 는 {value: 맥락["filePath"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `value present` 는 {value: 맥락["value"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `reference present` 는 {value: 맥락["reference"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `load absent` 는 {value: 맥락["load"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `filePath absent` 는 {value: 맥락["filePath"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `recognized absent` 는 {value: 맥락["recognized"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `percent above 100` 은 {value: 맥락["percent"], target: 100} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `operator differs from at least` 는 {value: 맥락["operator"], target: "at least"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `operator differs from less than` 는 {value: 맥락["operator"], target: "less than"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `maximum reached` 는 {value: 맥락["percent"], target: 100} 을 기준으로 하는 `expression`.`IsNotLessThan` 쓰는 규칙이다
- `operator differs from above` 는 {value: 맥락["operator"], target: "above"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `operator differs from at most` 는 {value: 맥락["operator"], target: "at most"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `half or below` 는 {value: 맥락["percent"], target: 50} 을 기준으로 하는 `expression`.`IsNotGreaterThan` 쓰는 규칙이다

- `alias registered` 는 {value: 맥락["aliases"], key: 맥락["alias"]} 을 기준으로 하는 `expression`.`HasKey` 쓰는 규칙이다

- `HTTP status constructed` 는 {value: 맥락["httpStatus"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `explicit refusal` 는 {value: 맥락["function"], target: "github.com/tangine/tangstd/go/pkg/errors.Response"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다

## tangdown:사안

- `do-http-status` 의 경우에
  1. `HTTP status constructed` 는 일반 규칙이다
  2. `explicit refusal` 는 예외 규칙이다
  3. `explicit refusal` 면 `HTTP status constructed` 무효다

- `declared-alias` 의 경우에
  1. `alias registered` 는 일반 규칙이다

- `unknown-reference` 의 경우에
  1. `known absent` 는 일반 규칙이다

- `unresolved-target` 의 경우에
  1. `known absent` 는 일반 규칙이다
  2. `alias provided` 는 예외 규칙이다
  3. `alias provided` 면 `known absent` 무효다

- `host-ready` 의 경우에
  1. `no errors` 는 일반 규칙이다

- `standard-library` 의 경우에
  1. `standard present` 는 일반 규칙이다

- `missing-host` 의 경우에
  1. `using absent` 는 일반 규칙이다

- `conflicting-binding` 의 경우에
  1. `checking present` 는 일반 규칙이다
  2. `declared absent` 는 예외 규칙이다
  3. `declared absent` 면 `checking present` 무효다

- `no repeated properties` 의 경우에
  1. `presumption` 는 일반 규칙이다
  2. `using present` 는 예외 규칙이다
  3. `arguments above 0` 은 예외 규칙이다
  4. `terms above 0` 은 예외 규칙이다
  5. `grounds above 0` 은 예외 규칙이다
  6. `using present` 면 `presumption` 무효다
  7. `arguments above 0` 이면 `presumption` 무효다
  8. `terms above 0` 이면 `presumption` 무효다
  9. `grounds above 0` 이면 `presumption` 무효다

- `repeated-properties` 의 경우에
  1. `declared present` 는 일반 규칙이다
  2. `no repeated properties applies` 는 `no repeated properties` 판정 쓰는 예외 규칙이다
  3. `no repeated properties applies` 면 `declared present` 무효다

- `valid interval` 의 경우에
  1. `presumption` 는 일반 규칙이다
  2. `duration absent` 는 예외 규칙이다
  3. `nonpositive interval` 는 예외 규칙이다
  4. `duration absent` 면 `presumption` 무효다
  5. `nonpositive interval` 면 `presumption` 무효다

- `invalid-interval` 의 경우에
  1. `clock absent` 는 일반 규칙이다
  2. `valid interval applies` 는 `valid interval` 판정 쓰는 예외 규칙이다
  3. `valid interval applies` 면 `clock absent` 무효다

- `undefined-term` 의 경우에
  1. `defined absent` 는 일반 규칙이다

- `typed-constant` 의 경우에
  1. `constant present` 는 일반 규칙이다
  2. `reference absent` 는 예외 규칙이다
  3. `reference absent` 면 `constant present` 무효다

- `invalid-spec` 의 경우에
  1. `list absent` 는 일반 규칙이다
  2. `fileSpec present` 는 예외 규칙이다
  3. `typed constant` 는 `typed-constant` 판정 쓰는 예외 규칙이다
  4. `fileSpec present` 면 `list absent` 무효다
  5. `typed constant` 면 `list absent` 무효다

- `array-object` 의 경우에
  1. `third level` 는 일반 규칙이다
  2. `arrayParent absent` 는 예외 규칙이다
  3. `object absent` 는 예외 규칙이다
  4. `arrayParent absent` 면 `third level` 무효다
  5. `object absent` 면 `third level` 무효다

- `excessive-depth` 의 경우에
  1. `depth above 2` 는 일반 규칙이다
  2. `array object` 는 `array-object` 판정 쓰는 예외 규칙이다
  3. `array object` 면 `depth above 2` 무효다

- `reserved-package` 의 경우에
  1. `reserved name` 는 일반 규칙이다

- `repeat-run` 의 경우에
  1. `trigger already used` 는 일반 규칙이다

- `invalid-extension` 의 경우에
  1. `unsupported extension` 는 일반 규칙이다

- `missing-local-case` 의 경우에
  1. `known absent` 는 일반 규칙이다
  2. `name empty` 는 예외 규칙이다
  3. `alias provided` 는 예외 규칙이다
  4. `name empty` 면 `known absent` 무효다
  5. `alias provided` 면 `known absent` 무효다

- `missing-trigger` 의 경우에
  1. `undo present` 는 일반 규칙이다
  2. `armed present` 는 예외 규칙이다
  3. `armed present` 면 `undo present` 무효다

- `checking-arguments` 의 경우에
  1. `arguments above 0` 은 일반 규칙이다
  2. `checking absent` 는 예외 규칙이다
  3. `checking absent` 면 `arguments above 0` 무효다

- `orphan-file` 의 경우에
  1. `fileSpec present` 는 일반 규칙이다
  2. `absolute present` 는 예외 규칙이다
  3. `path provided` 는 예외 규칙이다
  4. `absolute present` 면 `fileSpec present` 무효다
  5. `path provided` 면 `fileSpec present` 무효다

- `duplicate-names` 의 경우에
  1. `names repeated` 는 일반 규칙이다

- `unnamed-argument` 의 경우에
  1. `name empty` 는 일반 규칙이다
  2. `object absent` 는 예외 규칙이다
  3. `object absent` 면 `name empty` 무효다

- `reused-argument` 의 경우에
  1. `seen present` 는 일반 규칙이다
  2. `object absent` 는 예외 규칙이다
  3. `object absent` 면 `seen present` 무효다

- `unguarded-action` 의 경우에
  1. `doAction present` 는 일반 규칙이다
  2. `once present` 는 예외 규칙이다
  3. `once present` 면 `doAction present` 무효다

- `clock-schedule` 의 경우에
  1. `clock present` 는 일반 규칙이다
  2. `periodic absent` 는 예외 규칙이다
  3. `periodic absent` 면 `clock present` 무효다

- `host-stub` 의 경우에
  1. `stub present` 는 일반 규칙이다
  2. `host absent` 는 예외 규칙이다
  3. `host absent` 면 `stub present` 무효다

- `missing-registration` 의 경우에
  1. `host present` 는 일반 규칙이다
  2. `exported absent` 는 예외 규칙이다
  3. `registered present` 는 예외 규칙이다
  4. `exported absent` 면 `host present` 무효다
  5. `registered present` 면 `host present` 무효다

- `invalid-host-key` 의 경우에
  1. `key mismatch` 는 일반 규칙이다

- `generic-host` 의 경우에
  1. `generic present` 는 일반 규칙이다

- `value-signature` 의 경우에
  1. `value signature` 는 일반 규칙이다

- `unreadable-entry` 의 경우에
  1. `reason provided` 는 일반 규칙이다

- `invalid-usage` 의 경우에
  1. `problem provided` 는 일반 규칙이다

- `empty-name` 의 경우에
  1. `name empty` 는 일반 규칙이다

- `malformed-name` 의 경우에
  1. `utf8 absent` 는 일반 규칙이다

- `control-name` 의 경우에
  1. `control present` 는 일반 규칙이다

- `padded-name` 의 경우에
  1. `trim changes name` 는 일반 규칙이다

- `spaced-name` 의 경우에
  1. `consecutive present` 는 일반 규칙이다

- `reserved-helper` 의 경우에
  1. `helper name` 는 일반 규칙이다

- `hidden-output` 의 경우에
  1. `ignored file` 는 일반 규칙이다

- `test-output` 의 경우에
  1. `test file` 는 일반 규칙이다

- `platform-output` 의 경우에
  1. `platform present` 는 일반 규칙이다

- `valid constant fields` 의 경우에
  1. `presumption` 는 일반 규칙이다
  2. `fields present` 는 예외 규칙이다
  3. `strings present` 는 예외 규칙이다
  4. `load present` 는 예외 규칙이다
  5. `filePath present` 는 예외 규칙이다
  6. `fields present` 면 `presumption` 무효다
  7. `strings present` 면 `presumption` 무효다
  8. `load present` 면 `presumption` 무효다
  9. `filePath present` 면 `presumption` 무효다

- `invalid-constant-fields` 의 경우에
  1. `constant present` 는 일반 규칙이다
  2. `valid constant fields applies` 는 `valid constant fields` 판정 쓰는 예외 규칙이다
  3. `valid constant fields applies` 면 `constant present` 무효다

- `valid structure fields` 의 경우에
  1. `presumption` 는 일반 규칙이다
  2. `value present` 는 예외 규칙이다
  3. `reference present` 는 예외 규칙이다
  4. `strings present` 는 예외 규칙이다
  5. `load present` 는 예외 규칙이다
  6. `filePath present` 는 예외 규칙이다
  7. `value present` 면 `presumption` 무효다
  8. `reference present` 면 `presumption` 무효다
  9. `strings present` 면 `presumption` 무효다
  10. `load present` 면 `presumption` 무효다
  11. `filePath present` 면 `presumption` 무효다

- `invalid-structure-fields` 의 경우에
  1. `structure present` 는 일반 규칙이다
  2. `valid structure fields applies` 는 `valid structure fields` 판정 쓰는 예외 규칙이다
  3. `valid structure fields applies` 면 `structure present` 무효다

- `valid list fields` 의 경우에
  1. `presumption` 는 일반 규칙이다
  2. `value present` 는 예외 규칙이다
  3. `reference present` 는 예외 규칙이다
  4. `fields present` 는 예외 규칙이다
  5. `load present` 는 예외 규칙이다
  6. `filePath present` 는 예외 규칙이다
  7. `value present` 면 `presumption` 무효다
  8. `reference present` 면 `presumption` 무효다
  9. `fields present` 면 `presumption` 무효다
  10. `load present` 면 `presumption` 무효다
  11. `filePath present` 면 `presumption` 무효다

- `invalid-list-fields` 의 경우에
  1. `list present` 는 일반 규칙이다
  2. `valid list fields applies` 는 `valid list fields` 판정 쓰는 예외 규칙이다
  3. `valid list fields applies` 면 `list present` 무효다

- `valid filespec fields` 의 경우에
  1. `presumption` 는 일반 규칙이다
  2. `value present` 는 예외 규칙이다
  3. `reference present` 는 예외 규칙이다
  4. `fields present` 는 예외 규칙이다
  5. `strings present` 는 예외 규칙이다
  6. `load absent` 는 예외 규칙이다
  7. `filePath absent` 는 예외 규칙이다
  8. `value present` 면 `presumption` 무효다
  9. `reference present` 면 `presumption` 무효다
  10. `fields present` 면 `presumption` 무효다
  11. `strings present` 면 `presumption` 무효다
  12. `load absent` 면 `presumption` 무효다
  13. `filePath absent` 면 `presumption` 무효다

- `invalid-filespec-fields` 의 경우에
  1. `fileSpec present` 는 일반 규칙이다
  2. `valid filespec fields applies` 는 `valid filespec fields` 판정 쓰는 예외 규칙이다
  3. `valid filespec fields applies` 면 `fileSpec present` 무효다

- `well formed definition` 의 경우에
  1. `presumption` 는 일반 규칙이다
  2. `recognized absent` 는 예외 규칙이다
  3. `invalid constant fields applies` 는 `invalid-constant-fields` 판정 쓰는 예외 규칙이다
  4. `invalid structure fields applies` 는 `invalid-structure-fields` 판정 쓰는 예외 규칙이다
  5. `invalid list fields applies` 는 `invalid-list-fields` 판정 쓰는 예외 규칙이다
  6. `invalid filespec fields applies` 는 `invalid-filespec-fields` 판정 쓰는 예외 규칙이다
  7. `recognized absent` 면 `presumption` 무효다
  8. `invalid constant fields applies` 면 `presumption` 무효다
  9. `invalid structure fields applies` 면 `presumption` 무효다
  10. `invalid list fields applies` 면 `presumption` 무효다
  11. `invalid filespec fields applies` 면 `presumption` 무효다

- `invalid-definition` 의 경우에
  1. `presumption` 는 일반 규칙이다
  2. `well formed definition applies` 는 `well formed definition` 판정 쓰는 예외 규칙이다
  3. `well formed definition applies` 면 `presumption` 무효다

- `impossible-minimum` 의 경우에
  1. `percent above 100` 은 일반 규칙이다
  2. `operator differs from at least` 는 예외 규칙이다
  3. `operator differs from at least` 면 `percent above 100` 무효다

- `certain-minimum` 의 경우에
  1. `percent above 100` 은 일반 규칙이다
  2. `operator differs from less than` 는 예외 규칙이다
  3. `operator differs from less than` 면 `percent above 100` 무효다

- `impossible-lower` 의 경우에
  1. `maximum reached` 는 일반 규칙이다
  2. `operator differs from above` 는 예외 규칙이다
  3. `operator differs from above` 면 `maximum reached` 무효다

- `certain-lower` 의 경우에
  1. `maximum reached` 는 일반 규칙이다
  2. `operator differs from at most` 는 예외 규칙이다
  3. `operator differs from at most` 면 `maximum reached` 무효다

- `impossible-upper` 의 경우에
  1. `half or below` 는 일반 규칙이다
  2. `operator differs from less than` 는 예외 규칙이다
  3. `operator differs from less than` 면 `half or below` 무효다

- `certain-upper` 의 경우에
  1. `half or below` 는 일반 규칙이다
  2. `operator differs from at least` 는 예외 규칙이다
  3. `operator differs from at least` 면 `half or below` 무효다

- `impossible-maximum` 의 경우에
  1. `half or below` 는 일반 규칙이다
  2. `operator differs from at most` 는 예외 규칙이다
  3. `operator differs from at most` 면 `half or below` 무효다

- `certain-maximum` 의 경우에
  1. `half or below` 는 일반 규칙이다
  2. `operator differs from above` 는 예외 규칙이다
  3. `operator differs from above` 면 `half or below` 무효다

- `feasible gate` 의 경우에
  1. `presumption` 는 일반 규칙이다
  2. `impossible minimum applies` 는 `impossible-minimum` 판정 쓰는 예외 규칙이다
  3. `impossible lower applies` 는 `impossible-lower` 판정 쓰는 예외 규칙이다
  4. `impossible upper applies` 는 `impossible-upper` 판정 쓰는 예외 규칙이다
  5. `impossible maximum applies` 는 `impossible-maximum` 판정 쓰는 예외 규칙이다
  6. `impossible minimum applies` 면 `presumption` 무효다
  7. `impossible lower applies` 면 `presumption` 무효다
  8. `impossible upper applies` 면 `presumption` 무효다
  9. `impossible maximum applies` 면 `presumption` 무효다

- `impossible-gate` 의 경우에
  1. `presumption` 는 일반 규칙이다
  2. `feasible gate applies` 는 `feasible gate` 판정 쓰는 예외 규칙이다
  3. `feasible gate applies` 면 `presumption` 무효다

- `uncertain gate` 의 경우에
  1. `presumption` 는 일반 규칙이다
  2. `certain minimum applies` 는 `certain-minimum` 판정 쓰는 예외 규칙이다
  3. `certain lower applies` 는 `certain-lower` 판정 쓰는 예외 규칙이다
  4. `certain upper applies` 는 `certain-upper` 판정 쓰는 예외 규칙이다
  5. `certain maximum applies` 는 `certain-maximum` 판정 쓰는 예외 규칙이다
  6. `certain minimum applies` 면 `presumption` 무효다
  7. `certain lower applies` 면 `presumption` 무효다
  8. `certain upper applies` 면 `presumption` 무효다
  9. `certain maximum applies` 면 `presumption` 무효다

- `certain-gate` 의 경우에
  1. `presumption` 는 일반 규칙이다
  2. `uncertain gate applies` 는 `uncertain gate` 판정 쓰는 예외 규칙이다
  3. `uncertain gate applies` 면 `presumption` 무효다

## tangdown:업무

- `inspect packages` 를 한다면
  1. 맥락["folders"] 의 각 `folder` 에 대하여
    1. {action: 맥락["folder"]} 로 `ground`.`Apply` 한다

- `inspect hosts` 를 한다면
  1. 맥락["documents"] 의 각 `document` 에 대하여
    1. `host-ready` 면 {action: 맥락["document"]} 로 `ground`.`Apply` 한다

- `validate document` 를 한다면
  1. {action: 맥락["actions"]["checkNameForms"]} 로 `ground`.`Apply` 한다
  2. {action: 맥락["actions"]["checkReservedFileName"]} 로 `ground`.`Apply` 한다
  3. {action: 맥락["actions"]["checkDuplicateCaseNames"]} 로 `ground`.`Apply` 한다
  4. {action: 맥락["actions"]["checkDuplicateNodeNames"]} 로 `ground`.`Apply` 한다
  5. {action: 맥락["actions"]["checkDuplicateSeeAlias"]} 로 `ground`.`Apply` 한다
  6. {action: 맥락["actions"]["checkSeeAliasIdents"]} 로 `ground`.`Apply` 한다
  7. {action: 맥락["actions"]["checkDuplicateDefNames"]} 로 `ground`.`Apply` 한다
  8. {action: 맥락["actions"]["checkDefinitionKinds"]} 로 `ground`.`Apply` 한다
  9. {action: 맥락["actions"]["checkDuplicateRuleNames"]} 로 `ground`.`Apply` 한다
  10. {action: 맥락["actions"]["checkRuleBindings"]} 로 `ground`.`Apply` 한다
  11. {action: 맥락["actions"]["checkDuplicateEndpointNames"]} 로 `ground`.`Apply` 한다
  12. {action: 맥락["actions"]["referenceErrs"]} 로 `ground`.`Apply` 한다
  13. {action: 맥락["actions"]["checkInternalIntervals"]} 로 `ground`.`Apply` 한다
  14. {action: 맥락["actions"]["checkWithRefs"]} 로 `ground`.`Apply` 한다
  15. {action: 맥락["actions"]["checkWeights"]} 로 `ground`.`Apply` 한다
  16. {action: 맥락["actions"]["checkCaseExecs"]} 로 `ground`.`Apply` 한다
  17. {action: 맥락["actions"]["checkEndpointExecs"]} 로 `ground`.`Apply` 한다
  18. {action: 맥락["actions"]["checkUndoRequiresDo"]} 로 `ground`.`Apply` 한다
  19. {action: 맥락["actions"]["checkDoArgs"]} 로 `ground`.`Apply` 한다
  20. {action: 맥락["actions"]["checkRuleArgs"]} 로 `ground`.`Apply` 한다
  21. {action: 맥락["actions"]["checkSingleRunPerNode"]} 로 `ground`.`Apply` 한다
  22. {action: 맥락["actions"]["checkGoIdents"]} 로 `ground`.`Apply` 한다
  23. {action: 맥락["actions"]["checkCheckingCycle"]} 로 `ground`.`Apply` 한다
  24. {action: 맥락["actions"]["checkRunCycle"]} 로 `ground`.`Apply` 한다
  25. {action: 맥락["actions"]["checkAttackCycle"]} 로 `ground`.`Apply` 한다
  26. {action: 맥락["actions"]["checkSupersedeCycle"]} 로 `ground`.`Apply` 한다

- `validate references` 를 한다면
  1. {action: 맥락["actions"]["checkAttackRefs"]} 로 `ground`.`Apply` 한다
  2. {action: 맥락["actions"]["checkSupersedeRefs"]} 로 `ground`.`Apply` 한다
  3. {action: 맥락["actions"]["checkExecNodeRefs"]} 로 `ground`.`Apply` 한다
  4. {action: 맥락["actions"]["checkRunCaseRefs"]} 로 `ground`.`Apply` 한다
  5. {action: 맥락["actions"]["checkCheckingRefs"]} 로 `ground`.`Apply` 한다
  6. {action: 맥락["actions"]["checkCheckingAliasRefs"]} 로 `ground`.`Apply` 한다
  7. {action: 맥락["actions"]["checkDoCondAliasRefs"]} 로 `ground`.`Apply` 한다
  8. {action: 맥락["actions"]["checkEndpointCaseRefs"]} 로 `ground`.`Apply` 한다
  9. {action: 맥락["actions"]["checkInternalCaseRefs"]} 로 `ground`.`Apply` 한다
  10. {action: 맥락["actions"]["checkUsingAliasRefs"]} 로 `ground`.`Apply` 한다
  11. {action: 맥락["actions"]["checkSpecRefAliasRefs"]} 로 `ground`.`Apply` 한다
  12. {action: 맥락["actions"]["checkExecFuncAliasRefs"]} 로 `ground`.`Apply` 한다

- `validate identifiers` 를 한다면
  1. {action: 맥락["actions"]["checkSubjectPackage"]} 로 `ground`.`Apply` 한다
  2. {action: 맥락["actions"]["checkNamelessNames"]} 로 `ground`.`Apply` 한다
  3. {action: 맥락["actions"]["checkPackageIdents"]} 로 `ground`.`Apply` 한다
  4. {action: 맥락["actions"]["checkCaseLocalIdents"]} 로 `ground`.`Apply` 한다
  5. {action: 맥락["actions"]["checkStructFieldIdents"]} 로 `ground`.`Apply` 한다

- `lint document` 를 한다면
  1. {action: 맥락["actions"]["unguardedDoWarnings"]} 로 `ground`.`Apply` 한다
  2. {action: 맥락["actions"]["certaintyGateWarnings"]} 로 `ground`.`Apply` 한다
  3. {action: 맥락["actions"]["clockScheduleWarnings"]} 로 `ground`.`Apply` 한다

- `inspect package` 를 한다면
  1. {action: 맥락["actions"]["packageNameDiags"]} 로 `ground`.`Apply` 한다
  2. {action: 맥락["actions"]["duplicateNameDiags"]} 로 `ground`.`Apply` 한다
  3. {action: 맥락["actions"]["duplicateDocDiags"]} 로 `ground`.`Apply` 한다
  4. {action: 맥락["actions"]["identCollisionDiags"]} 로 `ground`.`Apply` 한다
  5. {action: 맥락["actions"]["memberDiags"]} 로 `ground`.`Apply` 한다
  6. {action: 맥락["actions"]["contextOrderDiags"]} 로 `ground`.`Apply` 한다
  7. {action: 맥락["actions"]["crossDocCycleDiags"]} 로 `ground`.`Apply` 한다
