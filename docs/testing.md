# Testy i pomiary

Po każdym etapie dopisujemy tu datowany wiersz: co sprawdzono, na
jakim commicie, jakim poleceniem i z jakim wynikiem.

## Warstwy

Opis w [ADR 0001](adr/0001-scope-and-acceptance.md), rozdział „Jak sprawdzamy”.

## Pomiary

| Data | Commit | Co | Polecenie | Wynik |
|---|---|---|---|---|
| 2026-12-23 | `a282599` | etapy 0 i 1: układ repozytorium, pokrycie wymagań, model, czytnik na korpusie Chinook i Sakila (6 skryptów, wzorce w `sqlread/testdata/golden`) | `go test ./...` (Go 1.26.6, darwin/arm64) | 3 pakiety, wszystkie testy przechodzą |
| 2026-12-23 | `9b4093e` | etap 2: lista zmian dla 13 par schematów × 3 silniki (wzorce `testdata/pairs/*/changes.<silnik>.txt`) | `go test ./...` (Go 1.26.6, darwin/arm64) | 4 pakiety, wszystkie testy przechodzą |
| 2026-12-23 | `720d56a` | etapy 3–5: skrypty `ALTER` dla 13 par × 3 silniki × 2 odmiany (wzorce `alter*.sql`), `CREATE` dla 6 skryptów korpusu × 3 silniki z odczytem zwrotnym, odczyt z bazy na udawanym sterowniku | `go test ./...` (Go 1.26.6, darwin/arm64) | 6 pakietów, wszystkie testy przechodzą |
| 2026-12-23 | `720d56a` | dowód na silniku SQLite 3.53.3 (`modernc.org/sqlite` v1.56.0, w pamięci): odczyt zwrotny korpusu i par; 13 par × 3 odmiany skryptu × z danymi i bez: załóż, wykonaj skrypt, odczytaj, porównaj, porównaj wiersze; przebudowa z widokiem i wyzwalaczem; wycofanie po zerwanym kluczu obcym | `cd tools/enginetest && GOPROXY=off go test .` | 5 testów przechodzi; `TestMySQLServer` i `TestPostgreSQLServer` pominięte (brak zgody na serwery: nie były uruchomione ani razu) |
| 2026-12-23 | `a571f96` | etapy 6 i 7: raport XML dla 13 par × 3 silniki (wzorce `report.<silnik>.xml`), zgodność z `report/report.xsd` (goxsdgo v0.8.0: 39 wzorców, 7 dokumentów dodatkowych, 6 dokumentów błędnych odrzuconych), polecenie `sqldiff` na plikach i na pliku bazy SQLite | `go test ./...` w module głównym, `tools/xsdcheck`, `cmd/sqldiff`, `tools/enginetest` (`GOPROXY=off`) | wszystkie testy przechodzą |
| 2026-12-23 | `1ad91ad` | etap 9: próba w kopii goslogicgo `7781105` (12 schematów: `sqldb.Create` kontra `ddl.Create` na trzech silnikach tekstem i na SQLite 3.53.3 na silniku; aktualizacja istniejącej bazy; `sqlimport` kontra `sqlread` na 6 skryptach) | `GOPROXY=off go test -v .` w module próby (`docs/trial-goslogicgo/`) | `TestCreateText`, `TestCreateSQLite`, `TestUpgrade` przechodzą; `TestImportAgainstSqlimport` wypisuje różnice (lista w README próby); testów własnych goslogicgo dla `sqlimport` i `sqldb` na podmienionym kodzie nie uruchamiano |
| 2026-12-23 | commit z tym wpisem | pierwszy przebieg na serwerach (zgoda właściciela z 2026-12-23): MySQL 9.6.0 i PostgreSQL 19.0, lokalne, bazy `sqldiff_test_<pid>_<n>` zakładane i usuwane przez test; 6 skryptów korpusu: załóż, odczytaj, porównaj; 13 par × 3 odmiany skryptu: załóż stary schemat, wykonaj skrypt, odczytaj, porównaj w obie strony (bez wierszy danych) | `cd tools/enginetest && SQLDIFF_TEST_MYSQL=… SQLDIFF_TEST_POSTGRES=… GOPROXY=off go test -count=1 .` | wszystkie testy przechodzą po poprawkach z tego commita; po testach na serwerach nie ma żadnej bazy `sqldiff_test_…` |
| 2026-12-23 | commit z tym wpisem | serwery z wierszami danych: 13 par × 3 odmiany × z wierszami i bez na MySQL 9.6.0 i PostgreSQL 19.0 (liczba wierszy tabel, które zostają, bez zmian); SQLite 3.53.3: 13 par × 6 odmian (3 bez wersji, 3 z `SQLiteVersion` = 3.53.3, czyli z `DROP COLUMN`, `ALTER COLUMN … NOT NULL` i `CHECK` w miejscu) × z danymi i bez | `cd tools/enginetest && SQLDIFF_TEST_MYSQL=… SQLDIFF_TEST_POSTGRES=… GOPROXY=off go test -count=1 .` | 7 testów przechodzi; na serwerach nie zostaje żadna baza `sqldiff_test_…` |
| 2026-12-23 | commit z tym wpisem | `COLLATE` kolumny (zmiana, nadanie, powrót do domyślnego) i warunek indeksu częściowego na SQLite 3.53.3 (bez wersji i z wersją), MySQL 9.6.0 i PostgreSQL 19.0: lista zmian, skrypt, wykonanie, drugie porównanie bez różnic, wiersze zostają | `cd tools/enginetest && SQLDIFF_TEST_MYSQL=… SQLDIFF_TEST_POSTGRES=… GOPROXY=off go test -count=1 .` | 10 testów przechodzi |
| 2026-12-23 | `fb09bdf` | porównanie z Atlas v1.4.9, sqldef 3.11.32, Skeema 1.14.2, migra 3.0 na 12 parach × 3 silniki × (pusta baza, z wierszami); sędzia: katalog silnika | `cd tools/compare && SQLDIFF_TEST_MYSQL=… SQLDIFF_TEST_POSTGRES=… GOPROXY=off go run . -migra V/bin/migra` (metoda: `docs/methodology.md`) | gosqldiffgo: SQLite 12/12 i 11/12, MySQL 12/12 i 12/12, PostgreSQL 11/12 i 10/12; pełny wynik w `docs/comparison-raw.txt` |
