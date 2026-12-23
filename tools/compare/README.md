# compare

Runs gosqldiffgo and other schema tools on the same task and writes what each of them did. The method, the
versions and how the other tools were installed are in [docs/methodology.md](../../docs/methodology.md).

```
SQLDIFF_TEST_MYSQL='user:password@tcp(127.0.0.1:3306)/' \
SQLDIFF_TEST_POSTGRES='postgres://user:password@127.0.0.1:5432/postgres' \
GOPROXY=off go run . -migra /path/to/venv/bin/migra > result.txt
```

- Without a server only SQLite is measured. `-v` adds everything a candidate printed, `-only NAME` runs one
  candidate, `-skip` names pairs to leave out.
- The program makes and drops only databases whose names start with `sqldiff_test_` (two for the task, and the
  temporary schema of Skeema); SQLite files are made in a temporary directory.
- The other tools are programs found in `PATH`: `atlas`, `mysqldef`, `psqldef`, `sqlite3def`, `skeema`, `migra`.
  A tool that is not installed shows as `failed` on every task.
- A separate module, because it links the database drivers. It is not part of the library and is not run in CI.
