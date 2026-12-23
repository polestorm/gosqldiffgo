# Porównanie (`diff`)

Źródło: ADR 0001 pkt 4, 5, 10, 11, kryteria K4 i K6; ADR 0002.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| DIFF-001 | `Compare` wymienia każdą różnicę w zakresie modelu (tabele, kolumny: typ, pustość, wartość domyślna, numerowanie przez bazę; klucz główny, `unique`, `check`, klucze obce, indeksy), każdą ze stałym kodem. Miarą są pary w `testdata/pairs` ze wzorcami `changes.<silnik>.txt`. Brak schematu to schemat pusty. |
| DIFF-002 | Każda zmiana ma klasę `safe`, `data` albo `destructive` i uzasadnienie klasy. Zmianę typu ocenia `TypeChange`. |
| DIFF-003 | Przemianowania nie zgadujemy: to usunięcie i dodanie. Gdy z tabeli znika dokładnie jedna kolumna i dochodzi dokładnie jedna tego samego typu (albo znika jedna tabela i dochodzi jedna o tych samych kolumnach), obie zmiany dostają wskazówkę `Rename`. |
| DIFF-004 | Schemat porównany z samym sobą nie daje zmian: także zapisany inaczej (wielkość liter, kolejność i nazwy ograniczeń, zapis typu i wartości domyślnej) i także po przeniesieniu na inny silnik. |
| DIFF-005 | Kolejność zmian jest ustalona (tabele w kolejności nowego schematu, usunięte na końcu; w tabeli kolumny, klucz, `unique`, `check`, klucze obce, indeksy), a dwa przebiegi dają ten sam tekst bajt w bajt. |
| DIFF-006 | Nazwy ograniczeń nie są porównywane; `unique` jako ograniczenie i jako zwykły indeks unikalny to to samo; `check` porównujemy po treści sprowadzonej przez `NormalizeExpr`, a z `Options.CheckByName` po nazwie. |
| DIFF-007 | `Result.Patch` daje schemat, który powstaje ze starego po wykonaniu wybranych zmian: ze wszystkimi zmianami jest równy nowemu, bez żadnej staremu. Służy do sprawdzenia skryptu, który części zmian nie wykonuje. |
| DIFF-008 | Porównanie kolumny (`COLLATE`) należy do modelu (`Column.Collation`): jego zmiana to `change.column-collation` klasy data, pusta nazwa znaczy porównanie domyślne, a w MySQL porównanie równe domyślnemu tabeli jest domyślnym. Skrypt wykonuje zmianę w każdym silniku (PostgreSQL `ALTER COLUMN … TYPE … COLLATE`, MySQL `MODIFY COLUMN`, SQLite przebudowa). `Options.KeepCollation` zostawia porównanie ze starego schematu, gdy nowy o nim milczy. Zmiana warunku indeksu częściowego to `change.index-change`. Dowód na trzech silnikach w `tools/enginetest`. |
