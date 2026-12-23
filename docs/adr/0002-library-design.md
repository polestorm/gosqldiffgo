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
6. **Czego model nie opisuje, tego nie gubimy przy przepisywaniu**: `Column.Extra` (`CHARACTER SET`, `COMMENT`,
   `ON UPDATE`, wyrażenie kolumny liczonej), `Table.Options` (`WITHOUT ROWID`, `STRICT`, `ENGINE=`),
   `Index.Extra` (`WHERE`), wyzwalacze SQLite (`Table.Attached`). Są zapisywane z powrotem dla tego samego
   silnika i **nie są porównywane**: sama ich zmiana nie daje zmiany na liście, a gdy kolumna albo tabela jest
   przepisywana, obowiązuje to, co ma nowy schemat, **a gdy nowy schemat o atrybucie milczy, zostaje wartość ze
   starego** (`inherit` w `ddl/alter.go`). Powód: nowy schemat bywa budowany w kodzie i nie zna np. `COLLATE`
   ani wyzwalaczy; przepisanie kolumny nie może ich po cichu zdjąć. Skutek: atrybutu spoza modelu nie da się
   tą biblioteką usunąć (pytanie otwarte 11).
   **[U] 2026-12-23: `COLLATE` kolumny i warunek indeksu częściowego są porównywane** (właściciel zgodził
   się na propozycję sesji). `Column.Collation` jest częścią modelu: zmiana to `change.column-collation`
   klasy data (inne reguły porównania mogą złamać `unique`), pusta nazwa znaczy porównanie domyślne i skrypt
   je wtedy ustawia. Dla schematów budowanych w kodzie, które porównań nie znają, jest
   `diff.Options.KeepCollation` (dawna reguła dziedziczenia, teraz jawna). Warunek indeksu częściowego był
   porównywany już wcześniej (`sameIndex`). Komentarze, `CHARACTER SET`, `ON UPDATE` i opcje tabeli zostają
   zachowywane i nieporównywane.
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
13. **Skrypt to lista poleceń, nie tekst** (`ddl.Script`): każde polecenie ma rodzaj (zwykłe, początek
    i koniec transakcji, `PRAGMA`, sprawdzenie), klasę, listę zmian, które wykonuje, i znacznik „wyłączone”.
    Tekst skryptu (`String`) powstaje z tej listy; `livedb.Apply` wykonuje listę. Dzięki temu program może
    wykonać skrypt sam i wie, które polecenie zawiodło.
14. **Zmiany niszczące są w skrypcie komentarzem** (ADR 0001 pkt 6), dopóki wywołujący nie ustawi
    `Options.Destructive`; `Options.SafeOnly` wyłącza także zmiany klasy `data`. Co skrypt z wyłączeniami
    zostawia w bazie, mówi `diff.Result.Patch`; tym samym sprawdzają to testy na silniku.
15. **PostgreSQL**: jedna transakcja; kolejność: zdjęcie kluczy obcych, indeksów i ograniczeń, nowe tabele,
    zmiany kolumn, usunięcie kolumn, klucze i `check`, indeksy, klucze obce, usunięcie tabel. Klucz obcy, który
    się nie zmienia, jest zdejmowany i zakładany ponownie, gdy zmienia się typ jego kolumny albo klucz, na
    który wskazuje. Zmiana typu, która nie jest poszerzeniem, dostaje `USING kolumna::typ`. Nazwy ograniczeń
    bierzemy ze starego schematu; gdy ich nie podaje, przyjmujemy nazwę domyślną silnika (`t_pkey`,
    `t_kol_key`, `t_kol_fkey`, `t_check`) i piszemy o tym uwagę.
16. **MySQL**: jedna zmiana `ALTER TABLE` na tabelę (kolumny przez `MODIFY COLUMN` z pełną definicją), klucze
    obce osobno przed i po. Transakcji nie ma, bo MySQL kończy ją przy każdej zmianie schematu; skrypt mówi
    to w uwadze. Indeks, który MySQL sam założył pod klucz obcy, nie jest zmianą, dopóki klucz zostaje
    (`diff`, tylko dla silnika MySQL).
17. **SQLite**: `ADD COLUMN`, `DROP COLUMN` i polecenia indeksów tam, gdzie silnik je przyjmuje; poza tym
    przebudowa tabeli według procedury z dokumentacji SQLite (nowa tabela `gosqldiff_new_<nazwa>`, kopia
    wierszy, usunięcie starej, zmiana nazwy, indeksy i wyzwalacze od nowa), w jednej transakcji, z
    `PRAGMA foreign_keys=OFF` przed nią, `PRAGMA foreign_key_check` przed jej końcem i `PRAGMA
    legacy_alter_table=ON` na czas przebudowy. To ostatnie wyszło z testu na silniku (2026-12-23, SQLite
    3.53.3): bez niego `RENAME` odmawia, gdy widok odwołuje się do tabeli, której przez chwilę nie ma.
    **[U] 2026-12-23: o wyborze między zmianą w miejscu a przebudową rozstrzyga wersja SQLite** (właściciel:
    „powinno sprawdzać, która wersja, i w zależności od tego stosować nowe wygodne funkcje lub starą żmudną
    przebudowę”). `ddl.Options.SQLiteVersion`: `DROP COLUMN` od 3.35.0; `ALTER COLUMN … SET/DROP NOT NULL`,
    `ADD CONSTRAINT … CHECK` i `DROP CONSTRAINT` od 3.53.0 (sprawdzone na silniku 3.53.3; numer 3.53.0 dla
    tych poleceń pochodzi z opisu wydania, starszych silników nie mieliśmy pod ręką). Bez wersji: przebudowa,
    która działa wszędzie, z uwagą w skrypcie. SQLite to biblioteka, więc wersję zna ten, kto wykona skrypt:
    program bierze ją z własnego połączenia (`livedb.Version`), a polecenie `sqldiff` dostaje ją przełącznikiem
    `-sqlite-version`, bo wersja wbudowana w `sqldiff` nic nie mówi o programie, który skrypt uruchomi.
    Zmiany typu, wartości domyślnej, kluczy i `check` bez nazwy nadal wymagają przebudowy na każdej wersji.
18. **Schemat z żywej bazy czytamy tak, jak silnik sam go zapisuje**, i tym samym czytnikiem co skrypty:
    SQLite z kolumny `sql` w `sqlite_master`, MySQL z `SHOW CREATE TABLE`, PostgreSQL z definicji, które
    daje katalog (`format_type`, `pg_get_expr`, `pg_get_constraintdef`, `pg_get_indexdef`), złożonych w skrypt
    postaci `pg_dump`. Jedna droga odczytu zamiast dwóch: baza i skrypt, z którego powstała, dają ten sam
    schemat z konstrukcji, a nie z uzgadniania dwóch czytników. Cena: odczyt zależy od zapisu definicji przez
    serwer; wersje serwerów, na których to sprawdzono, poda `docs/testing.md` po zgodzie właściciela.
19. **Zakres odczytu**: SQLite baza `main`, MySQL bieżąca baza (`DATABASE()`), PostgreSQL bieżący schemat
    (`current_schema()`). Inne schematy i bazy dołączone to wersja późniejsza.
20. **`livedb.Apply` pracuje na jednym połączeniu** (`*sql.Conn`; `ApplyDB` bierze je z puli), bo skrypt sam
    otwiera transakcję i w SQLite przełącza klucze obce, a to są ustawienia połączenia. Po błędzie wycofuje
    transakcję i przywraca ustawienia, które zmienił; połączeniu, które pracowało bez kluczy obcych, ich nie
    włącza.
21. **Sterowniki są tylko w module `tools/enginetest`** (`modernc.org/sqlite` v1.56.0 w czystym Go,
    `github.com/go-sql-driver/mysql` v1.11.0, `github.com/jackc/pgx/v5` v5.13.0; przypięte, w `NOTICE`).
    Biblioteka zna tylko `database/sql`.
22. **`schema.Resolve` przy przenoszeniu na inny silnik odrzuca to, czego tamten nie wykona**: wyrażenie jako
    wartość domyślną, indeks na wyrażeniu albo z warunkiem, `check` z rzutowaniem `::`; a nazwę indeksu, która
    w SQLite i PostgreSQL musi być jedna na schemat, uzupełnia nazwą tabeli. Każdy taki przypadek to uwaga.
23. **Raport** (`report`): jedna struktura Go (zmiany z numerami, uwagi, skrypt z odwołaniami poleceń do
    zmian) i jej zapis XML w przestrzeni nazw `urn:polestorm:gosqldiffgo:report:1`, ze schematem
    `report/report.xsd` (wbudowany jako `report.XSD`). XML pisze własny, mały zapis w pakiecie, więc moduł
    główny dalej nie ma zależności (pkt 1); zgodność ze schematem sprawdza `tools/xsdcheck` biblioteką
    `goxsdgo` v0.8.0. Kody zmian są w schemacie wzorcem, nie listą: czytnik ma przyjąć kod, którego nie zna.
    Raport nie zawiera czasu ani nazwy maszyny (litera D). Odczytu raportu z XML biblioteka nie ma: odbiorca
    w Go dostaje strukturę wprost, a inne narzędzia czytają XML według schematu (pytanie otwarte 15).
24. **Polecenie `sqldiff` tylko czyta.** Skryptu nie wykonuje, pliku SQLite otwiera w trybie tylko do odczytu.
    Wykonanie to decyzja programu albo człowieka (`livedb.Apply` w bibliotece); przełącznik `-apply` odpadł
    decyzją właściciela z 2026-12-23 (pytanie 16). Moduł `cmd/sqldiff` jest osobny, bo zawiera sterowniki.
