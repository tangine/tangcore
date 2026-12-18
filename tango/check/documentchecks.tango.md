## tango:Subject

- this document is `DocumentChecks` of `check`

## tango:See

- see `expression` from `tangostd/expression`
- see `ground` from `internal/ground`

## tango:Rules

- `at limit` uses `expression`.`IsTrue` with {value: ctx["atLimit"]}
- `rate inactive` uses `expression`.`IsNotTrue` with {value: ctx["positiveRate"]}

- `declared present` uses `expression`.`IsTrue` with {value: ctx["declared"]}
- `clock absent` uses `expression`.`IsNotTrue` with {value: ctx["clock"]}
- `structure present` uses `expression`.`IsTrue` with {value: ctx["structure"]}
- `list present` uses `expression`.`IsTrue` with {value: ctx["list"]}
- `presumption` uses `expression`.`IsTrue` with {value: true}
- `no errors` uses `expression`.`Equals` with {value: ctx["errors"], target: 0}
- `standard present` uses `expression`.`IsTrue` with {value: ctx["standard"]}
- `using absent` uses `expression`.`IsNotTrue` with {value: ctx["using"]}
- `checking present` uses `expression`.`IsTrue` with {value: ctx["checking"]}
- `declared absent` uses `expression`.`IsNotTrue` with {value: ctx["declared"]}
- `using present` uses `expression`.`IsTrue` with {value: ctx["using"]}
- `arguments above 0` uses `expression`.`IsGreaterThan` with {value: ctx["arguments"], target: 0}
- `terms above 0` uses `expression`.`IsGreaterThan` with {value: ctx["terms"], target: 0}
- `grounds above 0` uses `expression`.`IsGreaterThan` with {value: ctx["grounds"], target: 0}
- `duration absent` uses `expression`.`IsNotTrue` with {value: ctx["duration"]}
- `nonpositive interval` uses `expression`.`IsNotGreaterThan` with {value: ctx["length"], target: 0}
- `clock present` uses `expression`.`IsTrue` with {value: ctx["clock"]}
- `defined absent` uses `expression`.`IsNotTrue` with {value: ctx["defined"]}
- `constant present` uses `expression`.`IsTrue` with {value: ctx["constant"]}
- `reference absent` uses `expression`.`IsNotTrue` with {value: ctx["reference"]}
- `list absent` uses `expression`.`IsNotTrue` with {value: ctx["list"]}
- `fileSpec present` uses `expression`.`IsTrue` with {value: ctx["fileSpec"]}
- `third level` uses `expression`.`Equals` with {value: ctx["depth"], target: 3}
- `arrayParent absent` uses `expression`.`IsNotTrue` with {value: ctx["arrayParent"]}
- `object absent` uses `expression`.`IsNotTrue` with {value: ctx["object"]}
- `depth above 2` uses `expression`.`IsGreaterThan` with {value: ctx["depth"], target: 2}
- `reserved name` uses `expression`.`IsIn` with {value: ctx["package"], list: ["_", "main"]}
- `trigger already used` uses `expression`.`HasKey` with {value: ctx["triggers"], key: ctx["trigger"]}
- `unsupported extension` uses `expression`.`IsNotIn` with {value: ctx["extension"], list: [".md", ".geul"]}
- `known absent` uses `expression`.`IsNotTrue` with {value: ctx["known"]}
- `name empty` uses `expression`.`IsEmpty` with {value: ctx["name"]}
- `alias provided` uses `expression`.`IsNotEmpty` with {value: ctx["alias"]}
- `undo present` uses `expression`.`IsTrue` with {value: ctx["undo"]}
- `armed present` uses `expression`.`IsTrue` with {value: ctx["armed"]}
- `checking absent` uses `expression`.`IsNotTrue` with {value: ctx["checking"]}
- `absolute present` uses `expression`.`IsTrue` with {value: ctx["absolute"]}
- `path provided` uses `expression`.`IsNotEmpty` with {value: ctx["path"]}
- `names repeated` uses `expression`.`HasDuplicates` with {list: ctx["names"]}
- `seen present` uses `expression`.`IsTrue` with {value: ctx["seen"]}
- `doAction present` uses `expression`.`IsTrue` with {value: ctx["doAction"]}
- `once present` uses `expression`.`IsTrue` with {value: ctx["once"]}
- `periodic absent` uses `expression`.`IsNotTrue` with {value: ctx["periodic"]}
- `stub present` uses `expression`.`IsTrue` with {value: ctx["stub"]}
- `host absent` uses `expression`.`IsNotTrue` with {value: ctx["host"]}
- `host present` uses `expression`.`IsTrue` with {value: ctx["host"]}
- `exported absent` uses `expression`.`IsNotTrue` with {value: ctx["exported"]}
- `registered present` uses `expression`.`IsTrue` with {value: ctx["registered"]}
- `key mismatch` uses `expression`.`NotEquals` with {value: ctx["key"], target: ctx["function"]}
- `generic present` uses `expression`.`IsTrue` with {value: ctx["generic"]}
- `value signature` uses `expression`.`Equals` with {value: ctx["signature"], target: ctx["deprecated"]}
- `reason provided` uses `expression`.`IsNotEmpty` with {value: ctx["reason"]}
- `problem provided` uses `expression`.`IsNotEmpty` with {value: ctx["problem"]}
- `utf8 absent` uses `expression`.`IsNotTrue` with {value: ctx["utf8"]}
- `control present` uses `expression`.`IsTrue` with {value: ctx["control"]}
- `trim changes name` uses `expression`.`NotEquals` with {value: ctx["name"], target: ctx["trimmed"]}
- `consecutive present` uses `expression`.`IsTrue` with {value: ctx["consecutive"]}
- `helper name` uses `expression`.`Equals` with {value: ctx["file"], target: ctx["helper"]}
- `ignored file` uses `expression`.`MatchesPattern` with {value: ctx["file"], pattern: "^[_.]"}
- `test file` uses `expression`.`MatchesPattern` with {value: ctx["stem"], pattern: "_test$"}
- `platform present` uses `expression`.`IsTrue` with {value: ctx["platform"]}
- `fields present` uses `expression`.`IsTrue` with {value: ctx["fields"]}
- `strings present` uses `expression`.`IsTrue` with {value: ctx["strings"]}
- `load present` uses `expression`.`IsTrue` with {value: ctx["load"]}
- `filePath present` uses `expression`.`IsTrue` with {value: ctx["filePath"]}
- `value present` uses `expression`.`IsTrue` with {value: ctx["value"]}
- `reference present` uses `expression`.`IsTrue` with {value: ctx["reference"]}
- `load absent` uses `expression`.`IsNotTrue` with {value: ctx["load"]}
- `filePath absent` uses `expression`.`IsNotTrue` with {value: ctx["filePath"]}
- `recognized absent` uses `expression`.`IsNotTrue` with {value: ctx["recognized"]}
- `percent above 100` uses `expression`.`IsGreaterThan` with {value: ctx["percent"], target: 100}
- `operator differs from at least` uses `expression`.`NotEquals` with {value: ctx["operator"], target: "at least"}
- `operator differs from less than` uses `expression`.`NotEquals` with {value: ctx["operator"], target: "less than"}
- `maximum reached` uses `expression`.`IsNotLessThan` with {value: ctx["percent"], target: 100}
- `operator differs from above` uses `expression`.`NotEquals` with {value: ctx["operator"], target: "above"}
- `operator differs from at most` uses `expression`.`NotEquals` with {value: ctx["operator"], target: "at most"}
- `half or below` uses `expression`.`IsNotGreaterThan` with {value: ctx["percent"], target: 50}

- `alias registered` uses `expression`.`HasKey` with {value: ctx["aliases"], key: ctx["alias"]}

- `HTTP status constructed` uses `expression`.`IsTrue` with {value: ctx["httpStatus"]}
- `explicit refusal` uses `expression`.`Equals` with {value: ctx["function"], target: "github.com/toulminhq/tangostd/go/errors.Response"}

## tango:Cases

- in case of `do-http-status`
  1. `HTTP status constructed` is a general rule
  2. `explicit refusal` is an except rule
  3. don't `HTTP status constructed` when `explicit refusal`

- in case of `declared-alias`
  1. `alias registered` is a general rule

- in case of `unknown-reference`
  1. `known absent` is a general rule

- in case of `unresolved-target`
  1. `known absent` is a general rule
  2. `alias provided` is an except rule
  3. don't `known absent` when `alias provided`

- in case of `host-ready`
  1. `no errors` is a general rule

- in case of `standard-library`
  1. `standard present` is a general rule

- in case of `missing-host`
  1. `using absent` is a general rule

- in case of `conflicting-binding`
  1. `checking present` is a general rule
  2. `declared absent` is an except rule
  3. don't `checking present` when `declared absent`

- in case of `no repeated properties`
  1. `presumption` is a general rule
  2. `using present` is an except rule
  3. `arguments above 0` is an except rule
  4. `terms above 0` is an except rule
  5. `grounds above 0` is an except rule
  6. don't `presumption` when `using present`
  7. don't `presumption` when `arguments above 0`
  8. don't `presumption` when `terms above 0`
  9. don't `presumption` when `grounds above 0`

- in case of `repeated-properties`
  1. `declared present` is a general rule
  2. `no repeated properties applies` is an except rule checking `no repeated properties`
  3. don't `declared present` when `no repeated properties applies`

- in case of `valid interval`
  1. `presumption` is a general rule
  2. `duration absent` is an except rule
  3. `nonpositive interval` is an except rule
  4. don't `presumption` when `duration absent`
  5. don't `presumption` when `nonpositive interval`

- in case of `invalid-interval`
  1. `clock absent` is a general rule
  2. `valid interval applies` is an except rule checking `valid interval`
  3. don't `clock absent` when `valid interval applies`

- in case of `undefined-term`
  1. `defined absent` is a general rule

- in case of `typed-constant`
  1. `constant present` is a general rule
  2. `reference absent` is an except rule
  3. don't `constant present` when `reference absent`

- in case of `invalid-spec`
  1. `list absent` is a general rule
  2. `fileSpec present` is an except rule
  3. `typed constant` is an except rule checking `typed-constant`
  4. don't `list absent` when `fileSpec present`
  5. don't `list absent` when `typed constant`

- in case of `array-object`
  1. `third level` is a general rule
  2. `arrayParent absent` is an except rule
  3. `object absent` is an except rule
  4. don't `third level` when `arrayParent absent`
  5. don't `third level` when `object absent`

- in case of `excessive-depth`
  1. `depth above 2` is a general rule
  2. `array object` is an except rule checking `array-object`
  3. don't `depth above 2` when `array object`

- in case of `reserved-package`
  1. `reserved name` is a general rule

- in case of `repeat-run`
  1. `trigger already used` is a general rule

- in case of `invalid-extension`
  1. `unsupported extension` is a general rule

- in case of `missing-local-case`
  1. `known absent` is a general rule
  2. `name empty` is an except rule
  3. `alias provided` is an except rule
  4. don't `known absent` when `name empty`
  5. don't `known absent` when `alias provided`

- in case of `missing-trigger`
  1. `undo present` is a general rule
  2. `armed present` is an except rule
  3. don't `undo present` when `armed present`

- in case of `checking-arguments`
  1. `arguments above 0` is a general rule
  2. `checking absent` is an except rule
  3. don't `arguments above 0` when `checking absent`

- in case of `orphan-file`
  1. `fileSpec present` is a general rule
  2. `absolute present` is an except rule
  3. `path provided` is an except rule
  4. don't `fileSpec present` when `absolute present`
  5. don't `fileSpec present` when `path provided`

- in case of `duplicate-names`
  1. `names repeated` is a general rule

- in case of `unnamed-argument`
  1. `name empty` is a general rule
  2. `object absent` is an except rule
  3. don't `name empty` when `object absent`

- in case of `reused-argument`
  1. `seen present` is a general rule
  2. `object absent` is an except rule
  3. don't `seen present` when `object absent`

- in case of `unguarded-action`
  1. `doAction present` is a general rule
  2. `once present` is an except rule
  3. don't `doAction present` when `once present`

- in case of `fixed-edge`
  1. `at limit` is a general rule
  2. `rate inactive` is an except rule
  3. don't `at limit` when `rate inactive`

- in case of `clock-schedule`
  1. `clock present` is a general rule
  2. `periodic absent` is an except rule
  3. don't `clock present` when `periodic absent`

- in case of `host-stub`
  1. `stub present` is a general rule
  2. `host absent` is an except rule
  3. don't `stub present` when `host absent`

- in case of `missing-registration`
  1. `host present` is a general rule
  2. `exported absent` is an except rule
  3. `registered present` is an except rule
  4. don't `host present` when `exported absent`
  5. don't `host present` when `registered present`

- in case of `invalid-host-key`
  1. `key mismatch` is a general rule

- in case of `generic-host`
  1. `generic present` is a general rule

- in case of `value-signature`
  1. `value signature` is a general rule

- in case of `unreadable-entry`
  1. `reason provided` is a general rule

- in case of `invalid-usage`
  1. `problem provided` is a general rule

- in case of `empty-name`
  1. `name empty` is a general rule

- in case of `malformed-name`
  1. `utf8 absent` is a general rule

- in case of `control-name`
  1. `control present` is a general rule

- in case of `padded-name`
  1. `trim changes name` is a general rule

- in case of `spaced-name`
  1. `consecutive present` is a general rule

- in case of `reserved-helper`
  1. `helper name` is a general rule

- in case of `hidden-output`
  1. `ignored file` is a general rule

- in case of `test-output`
  1. `test file` is a general rule

- in case of `platform-output`
  1. `platform present` is a general rule

- in case of `valid constant fields`
  1. `presumption` is a general rule
  2. `fields present` is an except rule
  3. `strings present` is an except rule
  4. `load present` is an except rule
  5. `filePath present` is an except rule
  6. don't `presumption` when `fields present`
  7. don't `presumption` when `strings present`
  8. don't `presumption` when `load present`
  9. don't `presumption` when `filePath present`

- in case of `invalid-constant-fields`
  1. `constant present` is a general rule
  2. `valid constant fields applies` is an except rule checking `valid constant fields`
  3. don't `constant present` when `valid constant fields applies`

- in case of `valid structure fields`
  1. `presumption` is a general rule
  2. `value present` is an except rule
  3. `reference present` is an except rule
  4. `strings present` is an except rule
  5. `load present` is an except rule
  6. `filePath present` is an except rule
  7. don't `presumption` when `value present`
  8. don't `presumption` when `reference present`
  9. don't `presumption` when `strings present`
  10. don't `presumption` when `load present`
  11. don't `presumption` when `filePath present`

- in case of `invalid-structure-fields`
  1. `structure present` is a general rule
  2. `valid structure fields applies` is an except rule checking `valid structure fields`
  3. don't `structure present` when `valid structure fields applies`

- in case of `valid list fields`
  1. `presumption` is a general rule
  2. `value present` is an except rule
  3. `reference present` is an except rule
  4. `fields present` is an except rule
  5. `load present` is an except rule
  6. `filePath present` is an except rule
  7. don't `presumption` when `value present`
  8. don't `presumption` when `reference present`
  9. don't `presumption` when `fields present`
  10. don't `presumption` when `load present`
  11. don't `presumption` when `filePath present`

- in case of `invalid-list-fields`
  1. `list present` is a general rule
  2. `valid list fields applies` is an except rule checking `valid list fields`
  3. don't `list present` when `valid list fields applies`

- in case of `valid filespec fields`
  1. `presumption` is a general rule
  2. `value present` is an except rule
  3. `reference present` is an except rule
  4. `fields present` is an except rule
  5. `strings present` is an except rule
  6. `load absent` is an except rule
  7. `filePath absent` is an except rule
  8. don't `presumption` when `value present`
  9. don't `presumption` when `reference present`
  10. don't `presumption` when `fields present`
  11. don't `presumption` when `strings present`
  12. don't `presumption` when `load absent`
  13. don't `presumption` when `filePath absent`

- in case of `invalid-filespec-fields`
  1. `fileSpec present` is a general rule
  2. `valid filespec fields applies` is an except rule checking `valid filespec fields`
  3. don't `fileSpec present` when `valid filespec fields applies`

- in case of `well formed definition`
  1. `presumption` is a general rule
  2. `recognized absent` is an except rule
  3. `invalid constant fields applies` is an except rule checking `invalid-constant-fields`
  4. `invalid structure fields applies` is an except rule checking `invalid-structure-fields`
  5. `invalid list fields applies` is an except rule checking `invalid-list-fields`
  6. `invalid filespec fields applies` is an except rule checking `invalid-filespec-fields`
  7. don't `presumption` when `recognized absent`
  8. don't `presumption` when `invalid constant fields applies`
  9. don't `presumption` when `invalid structure fields applies`
  10. don't `presumption` when `invalid list fields applies`
  11. don't `presumption` when `invalid filespec fields applies`

- in case of `invalid-definition`
  1. `presumption` is a general rule
  2. `well formed definition applies` is an except rule checking `well formed definition`
  3. don't `presumption` when `well formed definition applies`

- in case of `impossible-minimum`
  1. `percent above 100` is a general rule
  2. `operator differs from at least` is an except rule
  3. don't `percent above 100` when `operator differs from at least`

- in case of `certain-minimum`
  1. `percent above 100` is a general rule
  2. `operator differs from less than` is an except rule
  3. don't `percent above 100` when `operator differs from less than`

- in case of `impossible-lower`
  1. `maximum reached` is a general rule
  2. `operator differs from above` is an except rule
  3. don't `maximum reached` when `operator differs from above`

- in case of `certain-lower`
  1. `maximum reached` is a general rule
  2. `operator differs from at most` is an except rule
  3. don't `maximum reached` when `operator differs from at most`

- in case of `impossible-upper`
  1. `half or below` is a general rule
  2. `operator differs from less than` is an except rule
  3. don't `half or below` when `operator differs from less than`

- in case of `certain-upper`
  1. `half or below` is a general rule
  2. `operator differs from at least` is an except rule
  3. don't `half or below` when `operator differs from at least`

- in case of `impossible-maximum`
  1. `half or below` is a general rule
  2. `operator differs from at most` is an except rule
  3. don't `half or below` when `operator differs from at most`

- in case of `certain-maximum`
  1. `half or below` is a general rule
  2. `operator differs from above` is an except rule
  3. don't `half or below` when `operator differs from above`

- in case of `feasible gate`
  1. `presumption` is a general rule
  2. `impossible minimum applies` is an except rule checking `impossible-minimum`
  3. `impossible lower applies` is an except rule checking `impossible-lower`
  4. `impossible upper applies` is an except rule checking `impossible-upper`
  5. `impossible maximum applies` is an except rule checking `impossible-maximum`
  6. don't `presumption` when `impossible minimum applies`
  7. don't `presumption` when `impossible lower applies`
  8. don't `presumption` when `impossible upper applies`
  9. don't `presumption` when `impossible maximum applies`

- in case of `impossible-gate`
  1. `presumption` is a general rule
  2. `feasible gate applies` is an except rule checking `feasible gate`
  3. don't `presumption` when `feasible gate applies`

- in case of `uncertain gate`
  1. `presumption` is a general rule
  2. `certain minimum applies` is an except rule checking `certain-minimum`
  3. `certain lower applies` is an except rule checking `certain-lower`
  4. `certain upper applies` is an except rule checking `certain-upper`
  5. `certain maximum applies` is an except rule checking `certain-maximum`
  6. don't `presumption` when `certain minimum applies`
  7. don't `presumption` when `certain lower applies`
  8. don't `presumption` when `certain upper applies`
  9. don't `presumption` when `certain maximum applies`

- in case of `certain-gate`
  1. `presumption` is a general rule
  2. `uncertain gate applies` is an except rule checking `uncertain gate`
  3. don't `presumption` when `uncertain gate applies`

## tango:Provides

- provides `inspect packages`
  1. for each `folder` in ctx["folders"]
    1. do `ground`.`Apply` with {action: ctx["folder"]}

- provides `inspect hosts`
  1. for each `document` in ctx["documents"]
    1. do `ground`.`Apply` with {action: ctx["document"]} when `host-ready`

- provides `validate document`
  1. do `ground`.`Apply` with {action: ctx["actions"]["checkNameForms"]}
  2. do `ground`.`Apply` with {action: ctx["actions"]["checkReservedFileName"]}
  3. do `ground`.`Apply` with {action: ctx["actions"]["checkDuplicateCaseNames"]}
  4. do `ground`.`Apply` with {action: ctx["actions"]["checkDuplicateNodeNames"]}
  5. do `ground`.`Apply` with {action: ctx["actions"]["checkDuplicateSeeAlias"]}
  6. do `ground`.`Apply` with {action: ctx["actions"]["checkSeeAliasIdents"]}
  7. do `ground`.`Apply` with {action: ctx["actions"]["checkDuplicateDefNames"]}
  8. do `ground`.`Apply` with {action: ctx["actions"]["checkDefinitionKinds"]}
  9. do `ground`.`Apply` with {action: ctx["actions"]["checkDuplicateRuleNames"]}
  10. do `ground`.`Apply` with {action: ctx["actions"]["checkRuleBindings"]}
  11. do `ground`.`Apply` with {action: ctx["actions"]["checkDuplicateEndpointNames"]}
  12. do `ground`.`Apply` with {action: ctx["actions"]["referenceErrs"]}
  13. do `ground`.`Apply` with {action: ctx["actions"]["checkInternalIntervals"]}
  14. do `ground`.`Apply` with {action: ctx["actions"]["checkWithRefs"]}
  15. do `ground`.`Apply` with {action: ctx["actions"]["checkWeights"]}
  16. do `ground`.`Apply` with {action: ctx["actions"]["checkCaseExecs"]}
  17. do `ground`.`Apply` with {action: ctx["actions"]["checkEndpointExecs"]}
  18. do `ground`.`Apply` with {action: ctx["actions"]["checkUndoRequiresDo"]}
  19. do `ground`.`Apply` with {action: ctx["actions"]["checkDoArgs"]}
  20. do `ground`.`Apply` with {action: ctx["actions"]["checkRuleArgs"]}
  21. do `ground`.`Apply` with {action: ctx["actions"]["checkSingleRunPerNode"]}
  22. do `ground`.`Apply` with {action: ctx["actions"]["checkGoIdents"]}
  23. do `ground`.`Apply` with {action: ctx["actions"]["checkCheckingCycle"]}
  24. do `ground`.`Apply` with {action: ctx["actions"]["checkRunCycle"]}
  25. do `ground`.`Apply` with {action: ctx["actions"]["checkAttackCycle"]}
  26. do `ground`.`Apply` with {action: ctx["actions"]["checkSupersedeCycle"]}

- provides `validate references`
  1. do `ground`.`Apply` with {action: ctx["actions"]["checkAttackRefs"]}
  2. do `ground`.`Apply` with {action: ctx["actions"]["checkSupersedeRefs"]}
  3. do `ground`.`Apply` with {action: ctx["actions"]["checkExecNodeRefs"]}
  4. do `ground`.`Apply` with {action: ctx["actions"]["checkRunCaseRefs"]}
  5. do `ground`.`Apply` with {action: ctx["actions"]["checkCheckingRefs"]}
  6. do `ground`.`Apply` with {action: ctx["actions"]["checkCheckingAliasRefs"]}
  7. do `ground`.`Apply` with {action: ctx["actions"]["checkDoCondAliasRefs"]}
  8. do `ground`.`Apply` with {action: ctx["actions"]["checkEndpointCaseRefs"]}
  9. do `ground`.`Apply` with {action: ctx["actions"]["checkInternalCaseRefs"]}
  10. do `ground`.`Apply` with {action: ctx["actions"]["checkUsingAliasRefs"]}
  11. do `ground`.`Apply` with {action: ctx["actions"]["checkSpecRefAliasRefs"]}
  12. do `ground`.`Apply` with {action: ctx["actions"]["checkExecFuncAliasRefs"]}

- provides `validate identifiers`
  1. do `ground`.`Apply` with {action: ctx["actions"]["checkSubjectPackage"]}
  2. do `ground`.`Apply` with {action: ctx["actions"]["checkNamelessNames"]}
  3. do `ground`.`Apply` with {action: ctx["actions"]["checkPackageIdents"]}
  4. do `ground`.`Apply` with {action: ctx["actions"]["checkCaseLocalIdents"]}
  5. do `ground`.`Apply` with {action: ctx["actions"]["checkStructFieldIdents"]}

- provides `lint document`
  1. do `ground`.`Apply` with {action: ctx["actions"]["unguardedDoWarnings"]}
  2. do `ground`.`Apply` with {action: ctx["actions"]["certaintyGateWarnings"]}
  3. do `ground`.`Apply` with {action: ctx["actions"]["clockScheduleWarnings"]}
  4. do `ground`.`Apply` with {action: ctx["actions"]["fixedEdgeWarnings"]}

- provides `inspect package`
  1. do `ground`.`Apply` with {action: ctx["actions"]["packageNameDiags"]}
  2. do `ground`.`Apply` with {action: ctx["actions"]["duplicateNameDiags"]}
  3. do `ground`.`Apply` with {action: ctx["actions"]["duplicateDocDiags"]}
  4. do `ground`.`Apply` with {action: ctx["actions"]["identCollisionDiags"]}
  5. do `ground`.`Apply` with {action: ctx["actions"]["memberDiags"]}
  6. do `ground`.`Apply` with {action: ctx["actions"]["contextOrderDiags"]}
  7. do `ground`.`Apply` with {action: ctx["actions"]["crossDocCycleDiags"]}
