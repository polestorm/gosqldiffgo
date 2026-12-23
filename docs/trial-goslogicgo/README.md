# Próba w goslogicgo (etap 9)

Data: 2026-12-23. gosqldiffgo: commit `c15619e`. goslogicgo: commit `7781105`, kopia z `git archive` w katalogu
tymczasowym; w repozytorium goslogicgo niczego nie zmieniono. Silnik: SQLite 3.53.3 (`modernc.org/sqlite`
v1.56.0, w pamięci). MySQL i PostgreSQL: tylko porównanie tekstów skryptów, bez serwera.

Repozytorium goslogicgo jest prywatne, więc tej próby nie da się powtórzyć z zewnątrz; żadna liczba z niej nie
trafia do README ani do porównania z innymi narzędziami. Publiczny odpowiednik to `tools/enginetest`.

## Co sprawdzono

Pliki `*.go.txt` w tym katalogu to moduł próby (`trial/` w kopii goslogicgo; rozszerzenie `.txt`, żeby nie
należały do żadnego modułu tutaj). Powtórzenie: `git archive HEAD | tar x -C <kopia>` w goslogicgo, pliki do
`<kopia>/trial/` bez `.txt`, w `go.mod` ścieżka do gosqldiffgo, `go.sum` z `tools/enginetest`, potem
`GOPROXY=off go test -v .`.

1. **`sqldb.Create` zastąpione przez `ddl.Create`** (`adapter.go`: `ToDiff` przekłada schemat slogic na model,
   `Create` oddaje listę poleceń jak dotąd). Na 12 schematach z `examples/` i `tools/demo/testdata`:
   - `TestCreateText`: skrypt dawnego `sqldb.Create` i skrypt gosqldiffgo, odczytane czytnikiem, opisują ten
     sam schemat, dla każdego z trzech silników. Wynik: bez różnic.
   - `TestCreateSQLite`: baza założona dawnym `sqldb.Create` i baza założona przez gosqldiffgo mają ten sam
     schemat; baza dawnego `sqldb.Create` porównana ze schematem programu nie daje żadnej zmiany; dane
     przykładów (`seed.sql`) wchodzą do obu. Wynik: bez różnic.
2. **Zmiana schematu istniejącej bazy** (`TestUpgrade`, to, na co czeka ADR goslogicgo z commita `7781105`):
   baza założona dawnym `sqldb.Create` z wierszami, nowszy schemat programu (dwie kolumny, tabela, indeks):
   5 zmian klasy `safe`, skrypt wykonany przez `livedb.ApplyDB`, po nim baza równa schematowi, wiersze są.
   Kolejna zmiana (`not null` na istniejącej kolumnie) ma klasę `data` i przy `SafeOnly` zostaje dla człowieka.
3. **`sqlimport` kontra `sqlread`** (`TestImportAgainstSqlimport`): sześć skryptów Chinook i Sakila czytanych
   oboma czytnikami. Liczba tabel zgodna we wszystkich (11, 11, 11, 16, 15, 16). Różnice niżej.

## Co wyszło

Braków, które blokują przejście, nie ma. Rzeczy, o których adapter w goslogicgo musi wiedzieć:

| # | Różnica | Kto ma rację / co z tym zrobić |
|---|---|---|
| 1 | W SQLite `sqldb.CreateSQLite` pisze typy składowania (`date` i `datetime` jako `TEXT`, `bool` jako `INTEGER`, `decimal` jako `NUMERIC`, `varchar(n)` jako `TEXT`), wartość `true` jako `1`, a `current_date` jako `(DATE('now', 'localtime'))`. | Adapter musi budować model dla SQLite tak samo (zrobione w `ToDiff`), inaczej każda baza „różni się” od schematu. Skutek: zmiana `decimal(12,2)` na `decimal(12,3)` nie jest na SQLite zmianą bazy, i słusznie. |
| 2 | Numerowanie w SQLite: goslogicgo pisze `AUTOINCREMENT`; model ma to w `Column.AutoNative = "autoincrement"`. | Adapter ustawia; bez tego powstaje `INTEGER PRIMARY KEY` bez `AUTOINCREMENT` (numery usuniętych wierszy mogą wrócić). |
| 3 | Warunek `check`: goslogicgo ma drzewo, gosqldiffgo tekst. | Adapter pisze tekst tak jak `sqldb` (funkcja `cond`); porównanie z bazą SQLite wychodzi bez różnic. Na MySQL i PostgreSQL serwer przepisuje warunek: patrz pytanie otwarte 10 (`CheckByName`), niesprawdzone na serwerze. |
| 4 | `sqlread` zachowuje kolumny, które `sqlimport` gubi (`BLOB`, `tsvector`: Sakila `staff.picture`, `film.fulltext`), i typy spoza sześciu typów slogic (`enum`, `year`, domeny) jako rodzaj `other` z zapisem silnika. | Wierniejszy odczyt; odwzorowanie na sześć typów slogic (i decyzja, co z kolumną binarną) zostaje w goslogicgo. |
| 5 | W SQLite kolumna `INTEGER PRIMARY KEY` jest w `sqlread` numerowana przez bazę (`Auto`), w `sqlimport` tylko z `AUTOINCREMENT` (Sakila: 14 kolumn). | `sqlread` mówi, co robi silnik. |
| 6 | `sqlread` zachowuje `on delete set null` (Sakila PostgreSQL `payment.rental_id`), wyrażenie jako wartość domyślną i `unique` założone osobnym indeksem; `sqlimport` je pomija. | Wierniejszy odczyt. |
| 7 | Skrypt, w którym nic nie wskazuje silnika: `sqlread` czyta go jako SQLite i mówi to notatką `note.assumed`; `sqlimport.Detect` oddaje pusty napis. | Odbiorca sprawdza notatkę, jeśli chce pytać użytkownika. |
| 8 | `sqlimport` nadaje nazwy slogic (`pascal`, unikanie słów zastrzeżonych), pisze plik schematu, ma `Only`, `Cascade`, `Relations`. | To zostaje w goslogicgo: gosqldiffgo daje model, nie plik schematu slogic. Z `sqlimport` zniknąłby skaner i parser (ok. 950 wierszy), zostałoby odwzorowanie (ok. 400). |

## Czego próba nie objęła

- MySQL i PostgreSQL na serwerze (brak zgody; pytanie otwarte 1 i 14).
- Podmiany w kodzie goslogicgo i jego testów `sqlimport` i `sqldb`: to praca sesji SLOGIC po wydaniu v0.1.0
  (moduł może zależeć tylko od wydanego, podpisanego tagu).
