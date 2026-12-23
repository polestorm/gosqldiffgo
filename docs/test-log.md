# Test log

Releases, fuzzing campaigns and corpus runs, one entry each. Entries are added, never corrected.

## Fuzzing

Rules: campaigns run on the family's fuzzing stations through `fuzzboard submit`; time is counted in core
hours per fuzzer. Short local checks (at most two minutes, two workers) only confirm a fix and are listed
separately.

### Local checks

| Date | Commit | Fuzzer | Where | Time | Executions | Found |
|---|---|---|---|---|---|---|
| 2026-12-23 | working tree after `752c715` | `ddl.FuzzAlter` | M4 (darwin/arm64), 2 workers | 4 s | 25 676 | `diff.Result.Patch` kept the old spelling of a type when only the numbering by the database changed (SQLite: `INTEGER KEY` to `INT KEY`); fixed, input kept in `ddl/testdata/fuzz/FuzzAlter` |
| 2026-12-23 | the same, with the fix | `ddl.FuzzAlter` | M4 (darwin/arm64), 2 workers | 60 s | 199 871 | nothing |
| 2026-12-23 | the same, with the fix | `sqlread.FuzzRead` | M4 (darwin/arm64), 2 workers | 30 s | 146 383 | nothing |

### Campaigns

No campaign has finished yet.

## Corpus runs

No run yet.
