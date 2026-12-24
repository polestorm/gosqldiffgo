# Test log

Releases, fuzzing campaigns and corpus runs, one entry each. Entries are added, never corrected.

## Releases

### v0.1.0, 2026-12-23

- Library code as in commit `46d44fe`; the commits after it up to the tag change only `tools/`, `cmd/` tests and
  documents. No module of the family is a dependency of the library; `tools/xsdcheck` uses goxsdgo v0.8.0
  (with goxmlgo v0.6.0).
- Tests at the tag: `go test ./...` in the main module and in `cmd/sqldiff`, `tools/xsdcheck`, `tools/enginetest`
  (SQLite 3.53.3, MySQL 9.6.0, PostgreSQL 19.0, all local), Go 1.26.6 darwin/arm64. `go vet` passes for
  linux/amd64 and windows/amd64; the tests were not run there, because GitHub Actions did not start (the
  account's billing) and no other machine was used for them.
- Fuzzing, **an exception to acceptance criterion K7** (24 core hours a fuzzer on the release candidate),
  decided by the owner on 2026-12-23 so that the projects waiting for the library are not held up: the tag was
  made while the campaign on `46d44fe` (P16, both fuzzers, 8 workers each, planned 6 h) was running, about
  1 h 20 min in, nothing found so far. Completed before it, each 24 core hours without a finding, on earlier
  code: `sqlread.FuzzRead` at `9e737e0` and `306a2a3`, `ddl.FuzzAlter` at `44d32ba`. The result of the
  running campaign is added below when it ends; a finding is fixed in v0.1.1.
- Comparison with other tools: [comparison-raw.txt](comparison-raw.txt), measured at `fb09bdf`.
- Added 2026-12-23 after the tag: the campaign on `46d44fe` reached its planned time without a finding, so the
  released code has the 24 core hours a fuzzer that criterion K7 asks for. No new inputs to take.

  | Date | Commit | Fuzzer | Station | From–to | Wall time | Workers | Core hours | Executions | Found |
  |---|---|---|---|---|---|---|---|---|---|
  | 2026-12-23 | `46d44fe` | `ddl.FuzzAlter` | P16 (linux/amd64, i9-13980HX) | 09:15–15:15 | 21 600 s | 8 (of 16 in the campaign) | 24.0 | 825 370 925 | nothing |
  | 2026-12-23 | `46d44fe` | `sqlread.FuzzRead` | P16 (linux/amd64, i9-13980HX) | 09:15–15:15 | 21 600 s | 8 (of 16 in the campaign) | 24.0 | 1 184 430 245 | nothing |

### v0.1.1, 2026-12-24

- Library code as in commit `d969a2e`: v0.1.0 plus one fix in `sqlread` (a doubled quote inside a quoted name,
  reported by goslogicgo). The commit with the tag changes only documents. Dependencies as in v0.1.0.
- Tests at the tag: `go test ./...` in the main module and in `cmd/sqldiff`, `tools/xsdcheck`, `tools/enginetest`
  (SQLite 3.53.3, MySQL 9.6.0, PostgreSQL 19.0, all local), Go 1.26.6 darwin/arm64. GitHub Actions on
  `d969a2e`: Linux, macOS and Windows, Go 1.26 and stable, all pass (the server tests skip there).
- Fuzzing on the released code, nothing found, no new inputs to take:

  | Date | Commit | Fuzzer | Station | From–to | Wall time | Workers | Core hours | Executions | Found |
  |---|---|---|---|---|---|---|---|---|---|
  | 2026-12-24 | `d969a2e` | `sqlread.FuzzRead` | M5 Pro (darwin/arm64) | 14:26–18:26 | 14 401 s | 6 | 24.0 | 1 586 477 187 | nothing |
  | 2026-12-24 | `d969a2e` | `ddl.FuzzAlter` | M5 Pro (darwin/arm64) | 14:26–18:26 | 14 401 s | 6 | 24.0 | 1 132 705 886 | nothing |

  Local check before the campaign: `sqlread.FuzzRead`, owner's Mac, 2 workers, 60 s, 395 225 executions,
  nothing found (with `-fuzzminimizetime 2s`: without it the run spends its time minimising new inputs).
- Comparison with other tools: not repeated; [comparison-raw.txt](comparison-raw.txt) was measured at `fb09bdf`
  and the fix does not touch any script of the comparison corpus.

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

| 2026-12-23 | `c15619e` | `sqlread.FuzzRead` | M5 Pro (darwin/arm64) | 01:05–01:15 | 600 s (of 80 min planned) | 6 | 1.0 | 23 844 888 | a panic in the reader: a column type with an unterminated `[` at the end of `ALTER TABLE … ADD` moved past the last token. Stopped at the finding; fixed after `65c1ad2`. |
| 2026-12-23 | `1ad91ad` | `ddl.FuzzAlter` | M5 Pro (darwin/arm64) | 01:15–01:16 | 47 s (of 40 min planned) | 12 | 0.16 | 764 371 | a foreign key that names no target columns and points to a table outside the schema compared as different from the same key with the columns named. Stopped at the finding; fixed after `65c1ad2`. |
| 2026-12-23 | `65c1ad2` | `ddl.FuzzAlter` | M5 Pro (darwin/arm64) | 01:16–01:23 | 428 s (of 160 min planned) | 6 | 0.71 | 12 806 730 | the same foreign-key finding, another input |
| 2026-12-23 | `65c1ad2` | `sqlread.FuzzRead` | M5 Pro (darwin/arm64) | 01:16–01:45 | 1700 s (of 160 min planned) | 6 | 2.8 | 152 438 459 | the same reader panic, another input |

None of these four runs reached its planned time, so none counts towards the 24 core hours per fuzzer of the
acceptance criteria. The four inputs are kept in `testdata/fuzz` of the two packages.

Local check after both fixes: `ddl.FuzzAlter`, owner's Mac, 2 workers, 110 s, 287 296 executions, nothing found.

Campaign of `9e737e0` (planned: 24 core hours a fuzzer, 6 workers × 240 min each, both at once):

| Date | Commit | Fuzzer | Station | From–to | Wall time | Workers | Core hours | Executions | Found |
|---|---|---|---|---|---|---|---|---|---|
| 2026-12-23 | `9e737e0` | `sqlread.FuzzRead` | M5 Pro (darwin/arm64) | 01:50–05:50 | 14 401 s | 6 | 24.0 | 1 749 367 570 | nothing; 2 153 new inputs in the station's cache |
| 2026-12-23 | `9e737e0` | `ddl.FuzzAlter` | M5 Pro (darwin/arm64) | 01:50–02:02 | 740 s (of 240 min planned) | 6 | 1.2 | 30 838 664 | an old foreign key that names no target columns and points to a table the new schema adds was taken as the same key as one that names other columns than that table's primary key; once the table exists the two differ. Stopped at the finding; fixed in the next commit (the old key's unknown target is now read from the new schema), input kept as `ddl/testdata/fuzz/FuzzAlter/52a381b6e928ea57`. |

`sqlread.FuzzRead` is the first run that reached its planned time: 24 core hours on the reader as it stands in
`9e737e0`. `ddl.FuzzAlter` has no completed run yet. The fix that followed changes package `diff` only; the
reader is unchanged, but both fuzzers are submitted again on the fixed commit so that the numbers of a release
come from one commit.

Local check after the fix: `ddl.FuzzAlter`, owner's Mac, 2 workers, 100 s, 120 681 executions, nothing found.

Campaign of `306a2a3` (planned as the one before):

| Date | Commit | Fuzzer | Station | From–to | Wall time | Workers | Core hours | Executions | Found |
|---|---|---|---|---|---|---|---|---|---|
| 2026-12-23 | `306a2a3` | `ddl.FuzzAlter` | M5 Pro (darwin/arm64) | 05:55–06:04 | 594 s (of 240 min planned) | 6 | 1.0 | 17 858 634 | a unique constraint written twice on the same columns (`A UNIQUE UNIQUE`): the list of changes names it once, and `diff.Result.Patch` removed only one of the two. Stopped at the finding; fixed in the next commit, input kept as `ddl/testdata/fuzz/FuzzAlter/38ec42ffc2f9c3ef`. |

`sqlread.FuzzRead` of this campaign was still running when this was written; its row follows when it ends. The
fix changes `diff/patch.go` only, so only `ddl.FuzzAlter` is submitted again on the fixed commit.

Local check after the fix: `ddl.FuzzAlter`, owner's Mac, 2 workers, 110 s, 35 073 executions, nothing found.

Campaign of `668181e` (`ddl.FuzzAlter` alone, 6 workers × 240 min planned):

| Date | Commit | Fuzzer | Station | From–to | Wall time | Workers | Core hours | Executions | Found |
|---|---|---|---|---|---|---|---|---|---|
| 2026-12-23 | `668181e` | `ddl.FuzzAlter` | M6 (darwin/arm64) | 06:09–06:27 | 1 127 s (of 240 min planned) | 6 | 1.9 | 71 427 203 | an old foreign key that names no target columns, while the new schema changes the primary key of the table it points to and the new key names the old columns: taken as the same key, though after the change the old one points to the new primary key. Stopped at the finding; fixed in the next commit (such a key is read against the table of the new schema), input kept as `ddl/testdata/fuzz/FuzzAlter/7d8e4d3cfcd13d4e`. |

Local check after the fix: `ddl.FuzzAlter`, owner's Mac, 2 workers, 110 s, 255 255 executions, nothing found.

Runs that reached their planned time on commits before the server tests (2026-12-23):

| Date | Commit | Fuzzer | Station | From–to | Wall time | Workers | Core hours | Executions | Found |
|---|---|---|---|---|---|---|---|---|---|
| 2026-12-23 | `306a2a3` | `sqlread.FuzzRead` | M5 Pro (darwin/arm64) | 05:55–09:55 | 14 400 s | 6 | 24.0 | 1 743 556 808 | nothing |
| 2026-12-23 | `44d32ba` | `ddl.FuzzAlter` | M6 (darwin/arm64) | 06:32–10:32 | 14 401 s | 6 | 24.0 | 1 387 617 616 | nothing |

This is the first completed run of `ddl.FuzzAlter`. The code changed after both commits (the server tests, the
SQLite version option, the collation of a column), so these runs do not count for the release candidate; the
campaign on `46d44fe` (P16) does.

A campaign on `1f1b48f` (queued before the collation of a column was added) also reached its planned time:

| Date | Commit | Fuzzer | Station | From–to | Wall time | Workers | Core hours | Executions | Found |
|---|---|---|---|---|---|---|---|---|---|
| 2026-12-23 | `1f1b48f` | `sqlread.FuzzRead` | M5 Pro (darwin/arm64) | 09:55–13:55 | 14 401 s | 6 | 24.0 | 1 578 469 841 | nothing |
| 2026-12-23 | `1f1b48f` | `ddl.FuzzAlter` | M5 Pro (darwin/arm64) | 09:55–13:55 | 14 401 s | 6 | 24.0 | 1 114 417 804 | nothing |

The library code of `1f1b48f` differs from the released one (`46d44fe`) by the collation of a column, so this
run does not count for v0.1.0 either. No new inputs to take.

## Corpus runs

No run yet.
