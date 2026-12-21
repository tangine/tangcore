## tangdown:Subject
- this document is `Scores` of `demo`
## tangdown:Definitions
- `labels` reads `JSON list` from "./labels.json"
## tangdown:Rules
- `allowed` uses `contains` with `labels` and {value: "red"}
- `positive` uses `score` with {value: ctx["item"]}
## tangdown:Cases
- in case of `selection`
  1. `allowed` is a general rule
- in case of `good`
  1. `positive` is a general rule
- in case of `good batch`
  1. `passed` is a general rule checking `good` for all `item` in ctx["items"]
- in case of `one good`
  1. `passed` is a general rule checking `good` for any `item` in ctx["items"]
- in case of `advance`
  - Cycles are allowed.
  - Alpha is 1.5.
  - Exponent is 2.
  1. `free` is a general rule using `score` with {value: 1.0}
  2. `block` is a counter rule using `score` with {value: 0.8}
  3. `noise` is a counter rule using `score` with {value: 0.4}
  4. don't `free` when `block`
  5. don't `block` when `noise`
  6. don't `noise` when `block`
- in case of `scaled`
  - Alpha is 1.5.
  - Exponent is 2.
  1. `free` is a general rule using `score` with {value: 1.0}
  2. `block` is a counter rule using `score` with {value: 0.8}
  3. don't `free` when `block`
## tangdown:Provides
- provides `inspect`
  1. `items` is required
  2. for each `item` in ctx["items"]
    1. for each `label` in ctx["labels"]
      1. do `record` once with {label: ctx["label"], value: judgments["good"]["verdict"]} when `good`
- provides `report`
  1. do `inspectJudgment` with {record: judgments["selection"], value: judgments["selection"]["verdict"], rows: judgments["selection"].results} when `selection`
  2. do `inspectJudgment` with {record: ctx["judgments"]["selection"], value: ctx["judgments"]["selection"]["verdict"], rows: judgments["selection"]["results"]} when `selection`
## tangdown:Internal
- on start
  1. do `record` with {label: 1}
- every 1s until `good batch`
  1. do `record` with {label: 2}
