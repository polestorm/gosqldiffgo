# ADR 0002: budowa biblioteki

Status: propozycje sesji SQLDIFF [P], przyjęte tymczasowo, żeby praca szła; do oceny przy odbiorze.
Data: 2026-12-23. Każdy punkt jest trzymany w jednym miejscu kodu (podanym w nawiasie), żeby dał się zmienić.

## Decyzje

1. **Moduł główny nie ma żadnej zależności.** ADR 0001 pkt 14 przewidywał `goxmlgo` do raportu; raport XML
   pisze jednak kilkadziesiąt wierszy własnego kodu (zapis, nie odczyt), a jego poprawność sprawdza `goxsdgo`
   w module narzędzi `tools/`, więc biblioteka zostaje bez zależności (litera „I”). Sterowniki baz też są
   tylko w `tools/` i `cmd/`. (`internal/project.TestDependencies`)
2. **Pakiety**: `schema` (model, typy trzech silników), `sqlread` (czytnik skryptów), `diff` (porównanie
   i klasy zmian), `ddl` (`CREATE` i skrypt `ALTER`), `livedb` (odczyt z żywej bazy i wykonanie skryptu przez
   `database/sql`), `report` (XML z XSD). Zależności idą w jedną stronę: wszystko zna `schema`, `ddl` i `report`
   znają `diff`.
3. **Typy neutralne**: do listy z ADR 0001 pkt 10 doszły liczba zmiennoprzecinkowa (`float`) i sama godzina
   (`time`), bo mają je wszystkie trzy silniki i oba korpusy. (`schema/types.go`)
4. **Typy porównujemy po sprowadzeniu obu schematów do silnika docelowego** (`schema.Resolve`). Schemat
   z kodu albo z innego silnika dostaje typy, jakie biblioteka sama by zapisała (`NativeFor`); potem na MySQL
   i PostgreSQL liczy się zapis kanoniczny typu (`ParseNative`: `INT(11)` i `integer` to w MySQL to samo),
   a w SQLite opis neutralny i powinowactwo (`INT` i `INTEGER` to to samo, bo SQLite i tak nie pilnuje typu).
   Dzięki temu „tekst bez długości w kluczu MySQL to `varchar(255)`” (ustalenie goslogicgo) jest w jednym
   miejscu i nie daje fałszywych różnic. (`schema/types.go`)
5. **Nazwy porównujemy bez wielkości liter ASCII** na każdym silniku; PostgreSQL sprowadza nazwę bez
   cudzysłowu do małych liter już przy czytaniu skryptu. Dwie tabele różniące się tylko wielkością liter to
   błąd schematu. (`schema.Fold`)
6. **Czego model nie opisuje, tego nie gubimy przy przepisywaniu**: `Column.Extra` (`COLLATE`, `COMMENT`,
   `ON UPDATE`, wyrażenie kolumny liczonej), `Table.Options` (`WITHOUT ROWID`, `STRICT`, `ENGINE=`),
   `Index.Extra` (`WHERE`), wyzwalacze SQLite (`Table.Attached`). Są zapisywane z powrotem dla tego samego
   silnika i **nie są porównywane**: sama ich zmiana nie daje zmiany na liście, a gdy kolumna albo tabela jest
   przepisywana, obowiązuje to, co ma nowy schemat.
7. **Czytnik jest nowy, wierny schematowi**, nie przeróbką `sqlimport`: tamten upraszczał do sześciu typów
   slogic, tu zostają typy rodzime, nazwy ograniczeń, klucze obce z kilku kolumn, `on update`, indeksy
   z wyrażeniem. Z `sqlimport` pochodzi sposób dzielenia skryptu na polecenia i rozpoznawania silnika.
   `CREATE TABLE`, którego nie da się przeczytać, jest błędem, nie uwagą: zgubiona tabela dałaby potem
   `DROP TABLE` w skrypcie. (`sqlread`)
8. **Tabele dziedziczące i partycje nie są w modelu** (lista `Skipped`, ostrzeżenie); tak samo zrobi odczyt
   z żywej bazy, żeby oba źródła dawały ten sam schemat.
9. **Kolejność kolumn nie jest porównywana.** `ADD COLUMN` dopisuje kolumnę na końcu; wymuszanie kolejności
   oznaczałoby przebudowę tabeli przy każdej dodanej kolumnie.
10. **Tożsamość obiektów przy porównaniu** (`diff/diff.go`): tabela i kolumna to nazwa; indeks to nazwa;
    klucz obcy to kolumny i cel; `unique` to lista kolumn (ograniczenie i zwykły indeks unikalny znaczą to samo,
    bo MySQL ich nie rozróżnia); `check` to treść warunku po `NormalizeExpr`. **Nazwy ograniczeń nie są
    porównywane**: silniki nadają je po swojemu (`t_pkey`, `t_ibfk_1`), więc porównanie skryptu z żywą bazą
    dawałoby same fałszywe różnice.
11. **Warunki `check` porównujemy jako tekst**, po zdjęciu wielkości liter, odstępów, nawiasów, cudzysłowów
    nazw i rzutowań PostgreSQL. Dwa warunki różniące się tylko nawiasami uchodzą za ten sam: to cena za to, że
    warunek odczytany z serwera (który dopisuje nawiasy) nie daje co uruchomienie pary „usuń i dodaj”. Serwery
    przepisują warunki także głębiej (`in` na `= ANY (ARRAY[…])`); na to jest `Options.CheckByName`
    (pytanie otwarte 10).
12. **Ocena zmiany typu** jest w jednej funkcji `diff.TypeChange` i patrzy na opis neutralny: szerzej to
    `safe`, węższa liczba to `data`, obcięty tekst, utracony ułamek albo konwersja, której może nie być, to
    `destructive` (ADR 0001 pkt 4).
