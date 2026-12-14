## tango:Subject
- this document is `Scores` of `demo`
## tango:Definitions
- `labels` reads `JSON list` from "./labels.json"
## tango:Rules
- `allowed` uses `contains` with `labels` and {value: "red"}
- `positive` uses `score` with {value: ctx["item"]}
## tango:Cases
- in case of `selection`
  1. `allowed` is a general rule
- in case of `good`
  1. `positive` is a general rule
- in case of `good batch`
  1. `passed` is a general rule checking `good` for all `item` in ctx["items"]
- in case of `one good`
  1. `passed` is a general rule checking `good` for any `item` in ctx["items"]
## tango:Provides
- provides `inspect`
  1. `items` is required
  2. for each `item` in ctx["items"]
    1. for each `label` in ctx["labels"]
      1. do `record` once with {label: ctx["label"]} when `good`
## tango:Internal
- on start
  1. do `record` with {label: 1}
- every 1s until `good batch`
  1. do `record` with {label: 2}
