# enginetest

Proof on real engines. A separate module, so that the library itself links no database driver.

```
GOPROXY=off go test .
```

- **SQLite** always runs, in memory, with the pure Go driver `modernc.org/sqlite`: every schema of the test
  corpus and of `testdata/pairs` is created, read back and compared; for every pair the generated script (safe
  changes only, default, with destructive changes) is run on a database with and without rows, the result is
  read back and compared with what the script was to make, and the rows are compared too.
- **MySQL** and **PostgreSQL** run only when a connection is given:

  ```
  SQLDIFF_TEST_MYSQL='user:password@tcp(127.0.0.1:3306)/' go test -run TestMySQLServer .
  SQLDIFF_TEST_POSTGRES='postgres://user:password@127.0.0.1:5432/postgres' go test -run TestPostgreSQLServer .
  ```

  The account must be allowed to create and drop databases. Each test works only in databases it creates
  itself, named `sqldiff_test_<pid>_<n>`, and drops them at the end; it reads and changes nothing else. Use a
  server you can afford to lose.
