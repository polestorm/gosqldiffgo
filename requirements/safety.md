# Bezpieczeństwo i niezależność

Źródło: ADR 0001 pkt 14 i kryteria K7, K8.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SAFE-001 | Moduł główny nie ma zależności. W modułach narzędzi zależność od rodziny go*go to wydany tag, nigdy pseudo-wersja. |
| SAFE-002 | Pakiety biblioteki importują tylko bibliotekę standardową i własny moduł; nie importują `net`, `os`, `os/exec`, `syscall`, `unsafe`, `plugin` ani cgo. |
| SAFE-003 | Czytnik skryptów na dowolnym wejściu kończy się wynikiem albo błędem ze stałym kodem: bez paniki, w czasie liniowym, w granicach `Options.MaxBytes`, `MaxTables`, `MaxColumns`; dwa przebiegi dają ten sam wynik. |
| SAFE-004 | Dwa dowolne skrypty przechodzą całą drogę (czytnik, porównanie dla każdego silnika, skrypt w trzech odmianach) bez paniki i z tym samym wynikiem w dwóch przebiegach; stary schemat z wykonaną całą listą zmian jest równy nowemu; schemat porównany z samym sobą nie daje zmian. Pilnuje tego `FuzzAlter`. |
