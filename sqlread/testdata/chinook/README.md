# Chinook

The schema part of the Chinook sample database, in the three flavours of SQL the importer reads.

- Source: https://github.com/lerocha/chinook-database, commit `7f67772503d71ba90f19283c38e93923addb43fa`,
  directory `ChinookDatabase/DataSources`. Copyright (c) 2008-2024 Luis Rocha, MIT License (`LICENSE.md` here).
- Taken on 2026-12-21. Each file here is the original cut before the section "Populate Tables" (the data is not
  needed to test reading of tables), with the byte order mark removed; nothing else is changed.

| File here | Original | SHA-256 of the original |
|---|---|---|
| `sqlite.sql` | `Chinook_Sqlite.sql` | `caf31d698a4a79c628215b552dfe6575e71be052ae02b8f18e763498f55f5d44` |
| `mysql.sql` | `Chinook_MySql.sql` | `68768623bac1fe6f92c317235735c706a54a28cc76ab175c194e99f994dadbd6` |
| `postgresql.sql` | `Chinook_PostgreSql.sql` | `e3fde5c1a5b51a2a91429a702c9ca6e69ba56e6c7f5e112724d70c3d03db695e` |
