# Raport (`report`)

Źródło: ADR 0001 pkt 5, 13, kryterium K7; ADR 0002 pkt 23.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| REP-001 | `report.New` składa wynik porównania i skrypt w jedną strukturę Go, a `XML` zapisuje ją jako dokument; wzorce `report.<silnik>.xml` w `testdata/pairs`. |
| REP-002 | Dokument jest poprawnym XML 1.0 i niesie te same dane co struktura, także gdy nazwy i definicje mają znaki `<`, `&`, cudzysłowy, końce wiersza albo znaki, których XML nie przyjmuje. Każda zmiana jest wskazana przez polecenie skryptu, które ją wykonuje albo pomija. Zgodność ze schematem `report.xsd` sprawdza moduł `tools/xsdcheck` biblioteką `goxsdgo`. |
| REP-003 | Raport jest deterministyczny: nie ma w nim czasu ani nazwy maszyny, a dwa przebiegi dają te same bajty. |
| REP-004 | Raport mówi wprost, czy program może wykonać zmiany bez człowieka (`CanApplyUnattended`, atrybut `unattended`): tylko gdy wszystkie są klasy `safe`. |
