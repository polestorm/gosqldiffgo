# Polecenie (`cmd/sqldiff`)

Źródło: ADR 0001 pkt 13; ADR 0002 pkt 24.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| CMD-001 | `sqldiff OLD NEW` dla dwóch skryptów daje to samo co biblioteka: skrypt, listę zmian albo raport XML, dla wskazanego silnika; status 0 bez różnic, 1 z różnicami. |
| CMD-002 | Stroną porównania może być żywa baza (plik SQLite, `sqlite:`, `mysql:`, `postgres://`). Polecenie bazę tylko czyta: pliku nie zmienia i nie zakłada. |
| CMD-003 | Błędne wywołanie albo nieczytelne wejście kończy się statusem 2 i komunikatem na wyjściu błędów; hasło z adresu bazy nie trafia do komunikatu. |
