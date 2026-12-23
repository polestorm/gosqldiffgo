# Wymagania

Każde wymaganie ma stały identyfikator i co najmniej jeden test, który odwołuje się do niego komentarzem
`// REQ: ID`. Pilnuje tego test w `internal/project` (wzór: `goslogicgo/internal/project/requirements_test.go`).
Plik wymagań ma status `szkic` albo `przyjęte`; tylko przyjęte muszą mieć test.

| Przedrostek | Plik | Zakres | Etap | Status |
|---|---|---|---|---|
| `API` | `api.md` | układ repozytorium, wersja Go, kody błędów | 0 | przyjęte |
| `SAFE` | `safety.md` | zależności, importy, wrogie wejście | 0, 8 | przyjęte |
| `MOD` | `model.md` | model schematu i typy trzech silników | 1 | przyjęte |
| `READ` | `read.md` | czytnik skryptów | 1 | przyjęte |
| `DIFF` | `diff.md` | lista zmian, kody, klasy | 2 | przyjęte |
| `DDL` | `ddl.md` | skrypt `CREATE` i `ALTER` dla trzech silników, przebudowa tabeli w SQLite | 3, 4 | przyjęte |
| `LIVE` | `live.md` | schemat z żywej bazy, wykonanie skryptu | 5 | przyjęte |
| `REP` | `report.md` | raport: struktura Go, XML, XSD | 6 | przyjęte |
| `CMD` | `cmd.md` | polecenie `sqldiff` | 7 | przyjęte |
