# Układ repozytorium i API

Źródło: reguły rodziny go*go, ADR 0001 pkt 14.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| API-001 | Każde przyjęte wymaganie z `requirements/` ma test z odwołaniem `REQ:`, a każde odwołanie wskazuje istniejące wymaganie. |
| API-002 | W katalogu głównym leżą najwyżej `LICENSE`, `NOTICE`, `README.md`, `go.mod`; szkielet `docs/` i `requirements/` jest na miejscu. |
| API-003 | Każdy `go.mod` repozytorium ma `go 1.26`; CI testuje na 1.26 i bieżącym wydaniu. |
| API-004 | Każdy kod błędu, uwagi i zmiany, który zwraca biblioteka, jest opisany w `docs/errors.md`, i odwrotnie. |
