# Model schematu (`schema`)

Źródło: ADR 0001 pkt 9, 10, 11; ADR 0002.

Status: przyjęte

| Id | Wymaganie |
|---|---|
| MOD-001 | Model (tabele, kolumny, klucz główny, `unique`, klucze obce, `check`, indeksy) da się zbudować w kodzie; `Validate` zwraca każdą niespójność ze stałym kodem. Nazwy porównujemy bez wielkości liter ASCII. |
| MOD-002 | `ParseNative` sprowadza zapis typu silnika do postaci kanonicznej: dwa zapisy jednego typu dają ten sam `Native`, a postać kanoniczna czyta się jako ona sama. `SameType` porównuje na serwerach zapis kanoniczny, a w SQLite opis neutralny i powinowactwo. |
| MOD-003 | Typ neutralny zapisany dla silnika (`NativeFor`) i odczytany z powrotem (`ParseNative`) jest tym samym typem neutralnym, na każdym z trzech silników. Tekst bez długości w kluczu albo indeksie MySQL dostaje `varchar(255)`. |
| MOD-004 | `Resolve` daje kopię schematu z typami wybranego silnika i nie zmienia argumentu; to, czego nie da się przenieść z innego silnika, wymienia w uwagach. |
| MOD-005 | `Schema.String` daje stały tekst schematu; `Clone` daje kopię niezależną od oryginału. |
