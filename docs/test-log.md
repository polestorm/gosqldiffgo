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

| 2026-12-23 | working tree after `a06a932`, with the second fix | `ddl.FuzzAlter` | owner's Mac (darwin/arm64), 2 workers | 100 s | 173 528 | nothing |

The station of the three checks above named "M4" is the owner's Mac.

### Campaigns

| Date | Commit | Fuzzer | Station | From–to | Wall time | Workers | Core hours | Executions | Found |
|---|---|---|---|---|---|---|---|---|---|
| 2026-12-23 | `c15619e` | `ddl.FuzzAlter` | M5 Pro (darwin/arm64) | 01:05–01:08 | 156 s (of 80 min planned) | 6 | 0.26 | 2 000 755 | `diff.Result.Patch` kept the old spelling of a type that the engine takes as the same (`INT` and `INT()` in SQLite, where the spelling decides whether a key is the row number); the campaign of this fuzzer stopped at the finding. Fixed in the next commit, input kept in `ddl/testdata/fuzz/FuzzAlter`. |

## Corpus runs

No run yet.
