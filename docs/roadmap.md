# Plan

Stan na 2026-12-23 (etapy 0–9 zrobione; 10 czeka na właściciela). Etapy są ułożone tak, żeby po każdym było coś, co działa i ma testy. Po etapie: wiersz
w `docs/testing.md`, kolumna „Stan” tutaj, wpis w `docs/CHANGELOG.md`, commit.

| # | Etap | Wynik | Stan |
|---|---|---|---|
| 0 | Szkielet | testy układu i pokrycia wymagań w `internal/project` (wzór: goslogicgo), CI, pierwsze pliki `requirements/` | zrobione 2026-12-23 |
| 1 | Model i czytnik skryptów | pakiet z modelem schematu i czytnikiem `CREATE TABLE`, `CREATE INDEX`, `ALTER TABLE … ADD CONSTRAINT` dla trzech dialektów; start od `goslogicgo/sqlimport`; lista pominiętych konstrukcji; korpus Chinook i Sakila | zrobione 2026-12-23 (pakiety `schema`, `sqlread`) |
| 2 | Porównanie | lista zmian ze stałymi kodami i klasami, w ustalonej kolejności; wzorce w `testdata/` | zrobione 2026-12-23 (pakiet `diff`, 13 par w `testdata/pairs`) |
| 3 | Skrypt dla PostgreSQL i MySQL | `ALTER` dla obu silników, kolejność z kluczami obcymi, zmiany niszczące jako komentarz | zrobione 2026-12-23 (pakiet `ddl`; na serwerach nie uruchomiono, czeka na zgodę) |
| 4 | Skrypt dla SQLite | `ALTER` tam, gdzie wystarcza, przebudowa tabeli tam, gdzie nie; test, że dane przeżywają | zrobione 2026-12-23 (dowód na SQLite 3.53.3 w `tools/enginetest`) |
| 5 | Schemat z żywej bazy | odczyt z `sqlite_schema` / `information_schema` / katalogu przez `database/sql`; moduł `tools/` ze sterownikiem SQLite; test „załóż, zmień, odczytaj, porównaj” na SQLite, a na serwerach po zgodzie | zrobione 2026-12-23 (pakiet `livedb`, `tools/enginetest`); testy serwerowe napisane, nieuruchomione |
| 6 | Raport | XML z XSD w repozytorium, te same dane jako struktury Go; test z `goxsdgo` | zrobione 2026-12-23 (pakiet `report`, `report/report.xsd`, `tools/xsdcheck` z goxsdgo v0.8.0) |
| 7 | Polecenie | `cmd/sqldiff`: dwa pliki albo plik i baza, wynik jako skrypt, lista albo raport | zrobione 2026-12-23 (moduł `cmd/sqldiff`; bazę tylko czyta) |
| 8 | Wrogie wejście | limity, fuzzery, pierwsza kampania przez `fuzzboard submit` | fuzzery `sqlread.FuzzRead` i `ddl.FuzzAlter` są, krótkie sprawdzenie lokalne 2026-12-23; kampania zlecona, wynik w `docs/test-log.md` |
| 9 | Próba w goslogicgo | w kopii roboczej goslogicgo (bez commita tam): `sqlimport` i `sqldb.Create` zastąpione tą biblioteką; lista braków wraca tutaj jako wymagania | zrobione 2026-12-23 w kopii poza repozytorium goslogicgo; wynik w `docs/trial-goslogicgo/README.md` (braków blokujących nie ma) |
| 10 | Porównanie z innymi narzędziami, README, v0.1.0 | po odbiorze przez właściciela | w toku od 2026-12-23: porównanie zrobione (`tools/compare`, `docs/methodology.md`), README z tabelą; zostaje 24 h rdzenia fuzzingu na kandydacie i wydanie v0.1.0 (zgoda właściciela do potwierdzenia w sesji) |
