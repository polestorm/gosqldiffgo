# Żywa baza (`livedb`)

Źródło: ADR 0001 pkt 8, 9, kryteria K2 i K3; ADR 0002 pkt 18–20.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| LIVE-001 | Schemat odczytany z bazy SQLite jest równy schematowi ze skryptu, z którego bazę założono, także gdy schemat zbudowano w kodzie. Sprawdza to moduł `tools/enginetest` na prawdziwym silniku. |
| LIVE-002 | `Apply` wykonuje skrypt na jednym połączeniu, pomija polecenia wyłączone, po błędzie albo po wierszu z zapytania sprawdzającego wycofuje transakcję skryptu, podaje numer polecenia i zostawia ustawienie kluczy obcych takie, jakie zastał. |
| LIVE-003 | Odczyt z MySQL (`SHOW CREATE TABLE`) i z PostgreSQL (katalog `pg_catalog`) daje ten sam schemat co równoważny skrypt; widoki, sekwencje, wyzwalacze, procedury i tabele dziedziczące trafiają do listy pominiętych. Bez serwera sprawdza to test na udawanym sterowniku. |
| LIVE-004 | Błędy odczytu i wykonania mają stałe kody (`livedb.*`) i niosą zapytanie oraz błąd sterownika. |
| LIVE-005 | Testy na serwerach MySQL i PostgreSQL ruszają tylko po podaniu połączenia w zmiennej środowiska i pracują wyłącznie w bazach `sqldiff_test_…`, które same zakładają i usuwają. |
| LIVE-006 | `Version` podaje wersję silnika po drugiej stronie połączenia; dla SQLite to wersja biblioteki tego połączenia, czyli ta, o którą pyta `ddl.Options.SQLiteVersion`, gdy skrypt wykona to samo połączenie. |
