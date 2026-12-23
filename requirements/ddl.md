# Skrypty (`ddl`)

Źródło: ADR 0001 pkt 3, 6, 7, 12, kryteria K3 i K5; ADR 0002 pkt 13–17.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| DDL-001 | `Alter` daje dla PostgreSQL i MySQL skrypt, który wykonuje listę zmian: w kolejności, która nie zrywa kluczy obcych (klucz jest zdejmowany na czas zmiany typu kolumny albo klucza, na który wskazuje), z nazwami ograniczeń ze starego schematu, a gdy ich tam nie ma, z nazwą domyślną silnika i uwagą. Miarą są wzorce `alter.<silnik>.sql` w `testdata/pairs`. |
| DDL-002 | Zmiana niszcząca jest w skrypcie komentarzem z kodem i klasą, chyba że wywołujący ustawi `Options.Destructive`; `Options.SafeOnly` zostawia do wykonania tylko zmiany bezpieczne. Każde polecenie mówi, które zmiany wykonuje (`Statement.Changes`) i jaką ma klasę. |
| DDL-003 | `Create` zapisuje cały schemat dla wybranego silnika; odczytany z powrotem czytnikiem daje ten sam schemat, a na SQLite założona nim baza nie różni się od schematu. |
| DDL-004 | Dla SQLite skrypt używa `ALTER TABLE` tam, gdzie silnik na to pozwala (nowa kolumna bez ograniczeń, których `ADD COLUMN` nie przyjmuje, usunięcie kolumny, do której nic się nie odwołuje, indeksy), a w pozostałych przypadkach przebudowuje tabelę. Wykonany na bazie daje schemat bez różnic względem tego, co miał zrobić; drugi skrypt jest pusty. |
| DDL-005 | Przebudowa tabeli w SQLite nie gubi wierszy, indeksów ani wyzwalaczy tabeli, nie psuje widoków i kończy się sprawdzeniem kluczy obcych; wartości kolumn, które zostają, są po skrypcie takie same. |
| DDL-007 | Dla SQLite o tym, co da się zmienić w miejscu, rozstrzyga wersja biblioteki, która wykona skrypt (`Options.SQLiteVersion`, w poleceniu `-sqlite-version`): `DROP COLUMN` od 3.35.0, `ALTER COLUMN … SET/DROP NOT NULL`, `ADD CONSTRAINT … CHECK` i `DROP CONSTRAINT` od 3.53.0. Bez podanej wersji skrypt przebudowuje tabelę wszędzie tam, gdzie musiałaby to zrobić starsza biblioteka, i mówi o tym w uwadze. Obie odmiany przechodzą dowód na silniku. |
| DDL-006 | Wynik jest deterministyczny: te same schematy dają ten sam skrypt bajt w bajt. |
