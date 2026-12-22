# Czytnik skryptów (`sqlread`)

Źródło: ADR 0001 pkt 8 i 11, kryterium K1; punkt wyjścia: wymagania IMP-001…004 pakietu `sqlimport` w goslogicgo.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| READ-001 | `Read` czyta skrypt bazy zapisany dla SQLite, MySQL albo PostgreSQL, także w postaci, jaką dają `sqlite3 .dump`, `mysqldump` i `pg_dump`, i oddaje schemat w modelu. Miarą są skrypty Chinook i Sakila w trzech dialektach (wzorce w `sqlread/testdata/golden`). |
| READ-002 | Silnik podaje wywołujący albo rozpoznaje go `Detect`; gdy nic go nie zdradza, skrypt jest czytany jak SQLite i mówi o tym ostrzeżenie. |
| READ-003 | Czytnik przyjmuje: ograniczenia przy kolumnie i przy tabeli z nazwami, klucze z kilku kolumn, `on delete` i `on update`, wartości domyślne (liczba, tekst, wartość logiczna, bieżąca data i czas, wyrażenie), klucz nadawany przez bazę w zapisie każdego silnika, kolumny liczone, indeksy (także unikalne, z wyrażeniem, z warunkiem, z metodą), `alter table … add` i `modify`, `drop table`. Treść wyzwalaczy i procedur oraz dane po `COPY` nie są brane za polecenia. |
| READ-004 | `CREATE TABLE`, którego nie da się przeczytać bez zgadywania, daje błąd `sqlread.syntax` z numerem wiersza; przekroczenie limitów daje `sqlread.too-large` albo `sqlread.limit`. |
| READ-005 | Czego czytnik nie przeniósł, tego nie pomija po cichu: obiekty spoza modelu są na liście `Schema.Skipped`, a polecenia pominięte, dane i zmiany, których nie zastosował, w `Result.Notes`; ostrzeżenie znaczy, że odczytany schemat może różnić się od tego, który buduje skrypt. |
