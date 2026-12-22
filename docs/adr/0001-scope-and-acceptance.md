# ADR 0001: zakres i kryteria gotowości

Status: przyjęty w części oznaczonej [U]; części [P] to propozycje do potwierdzenia przy odbiorze.
Data: 2026-12-23. Zapisała sesja SLOGIC na zlecenie właściciela; dalej prowadzi sesja SQLDIFF, a jej
decyzje o budowie biblioteki są w [ADR 0002](0002-library-design.md).

[U] to decyzja właściciela (Michał). [P] to propozycja Claude'a: wolno na niej budować, ale przy odbiorze
właściciel może ją zmienić, więc każdą trzymamy w jednym miejscu kodu.

## Kontekst

Język slogic (`goslogicgo`) uruchamia programy na SQLite, MySQL i PostgreSQL. Schemat bazy jest plikiem
programu. Gdy autor go zmieni, baza z danymi zostaje w starej postaci i dziś program umie tylko powiedzieć
„brakuje tabel”. W rodzinie go*go nie ma biblioteki, która porównuje schematy: są tylko części w goslogicgo
(czytnik skryptów `sqlimport`, model `schema`, pisanie `CREATE TABLE` w `sqldb`).

Właściciel, 2026-12-23: „warto utworzyć agnostyczną bibliotekę do porównywania plików SQL w celu wykrycia
różnic (…) dla naszych baz: pg, lite, my… diff, który by sam oceniał zmiany i tworzył skrypty alterujące
strukturę, a dodatkowo dające jasne odpowiedzi, np. w pliku XML, będące dla odbiorcy typu sform informacją,
które formularze warto uaktualnić, lub dla slogic podpowiadające, co trzeba usunąć, a co można by dodać”.

## Decyzje

1. **[U] Osobne repozytorium `gosqldiffgo`, niezależne od sform i slogic.** Biblioteka nie wie o żadnym z nich
   i od nich nie zależy. To one będą z niej korzystać.
2. **[U] Trzy silniki: SQLite, MySQL, PostgreSQL.** Cel dla MySQL to MySQL 8 i nowszy, nie MariaDB (decyzja
   właściciela dla goslogicgo z 2026-12-22; MariaDB może dojść później jako osobny przebieg).
3. **[U] Trzy wyniki**: lista różnic, skrypt `ALTER` dla wybranego silnika, raport dla innych narzędzi.
4. **[U] Biblioteka sama ocenia zmiany.** [P] Trzy klasy: `safe` (nic nie ginie i nic nie może się nie udać
   z powodu danych: nowa tabela, nowa kolumna dopuszczająca puste albo z wartością domyślną, nowy indeks
   nieunikalny), `data` (powodzenie zależy od danych w tabeli: `not null` na istniejącej kolumnie, nowy
   `unique`, nowy klucz obcy, nowy `check`, zawężenie typu) i `destructive` (giną dane: usunięta tabela albo
   kolumna, skrócenie tekstu, zmiana typu bez pewnej konwersji).
5. **[U] Przemianowania nie zgadujemy.** Zmiana nazwy kolumny albo tabeli to usunięcie starej i dodanie
   nowej: „to zawsze działa, choć daje bez sensu pracę”. Wglądu w dane biblioteka do tego nie potrzebuje.
   [P] Raport oznacza taką parę jako możliwe przemianowanie (ten sam typ, jedna kolumna znika, jedna dochodzi),
   żeby człowiek mógł poprawić skrypt; wskazówki od autora („to jest przemianowanie”) są w otwartych pytaniach.
6. **[U] SQLite: tam, gdzie `ALTER TABLE` nie wystarcza, przebudowa tabeli „naokoło”.** Stan sprawdzony
   2026-12-23 na stronie https://www.sqlite.org/lang_altertable.html: SQLite ma `RENAME TO`, `RENAME COLUMN`,
   `ADD COLUMN` (z ograniczeniami: bez klucza głównego i `unique`, `not null` tylko z niepustą wartością
   domyślną, bez `CURRENT_*` i wyrażenia w nawiasie jako wartości domyślnej, klucz obcy tylko z domyślnym
   `NULL`), `DROP COLUMN` (odmawia, gdy kolumna jest w kluczu, `unique`, indeksie, `check`, kluczu obcym,
   kolumnie liczonej, wyzwalaczu albo widoku) oraz od 3.53.0 `ALTER COLUMN … SET/DROP NOT NULL` i dodawanie
   oraz usuwanie `check`. Dalej nie zmienia typu kolumny, klucza głównego, `unique` ani kluczy obcych: do tego
   służy opisana tam procedura (nowa tabela, kopia danych, usunięcie starej, zmiana nazwy, odtworzenie
   indeksów, `PRAGMA foreign_key_check`, wszystko w transakcji przy wyłączonych kluczach obcych). Numery wersji
   SESJA SQLDIFF sprawdza na stronie jeszcze raz, zanim od nich uzależni kod; [P] skrypt używa nowszych form
   tylko wtedy, gdy wywołujący poda wersję SQLite, a bez niej wybiera drogę działającą wszędzie.
7. **[U] Raport ma pomagać sform i slogic „jutro”.** [P] Raport jest o bazie, nie o formularzach: mówi, która
   tabela, kolumna, klucz albo indeks doszły, zniknęły albo się zmieniły, każdy wpis ze stałym kodem zmiany.
   To, które okno czyta którą kolumnę, wie tylko goslogicgo, i ono łączy raport ze swoją wiedzą. Postać: XML
   z własnym XSD w repozytorium (wzór: profil w `gomssql2pggo`, schemat w `gosettingsgo`) oraz te same dane
   jako struktury Go.
8. **[P] Dwa źródła schematu.** (a) Skrypt SQL napisany dla jednego z trzech silników: `CREATE TABLE`,
   `CREATE INDEX`, `ALTER TABLE … ADD CONSTRAINT` (tak piszą zrzuty). (b) Żywa baza przez `database/sql`
   i połączenie podane przez wywołującego. Biblioteka nie łączy sterowników: te są tylko w osobnych modułach
   `tools/`. Program slogic potrzebuje (b), żeby porównać swój schemat z bazą, na której stoi.
9. **[P] Model jest publiczny i da się go zbudować w kodzie.** goslogicgo ma własny zapis schematu
   (`schema.sql` w zapisie neutralnym) i przeliczy go na model biblioteki sam; biblioteka tego zapisu nie zna.
10. **[P] Porównanie działa także między silnikami** na poziomie typów neutralnych (tekst, liczba całkowita,
    dziesiętna, logiczna, data, data z czasem, dane binarne, inne): schemat ze skryptu MySQL da się porównać
    z bazą PostgreSQL. Typ rodzimy zostaje w modelu obok neutralnego i w obrębie jednego silnika porównujemy
    go dokładnie.
11. **[P] Zakres pierwszej wersji**: tabele, kolumny (typ, pustość, wartość domyślna, klucz nadawany przez
    bazę), klucz główny także z kilku kolumn, `unique`, `check`, klucze obce z `on delete`/`on update`, indeksy
    (unikalne, z kilku kolumn). Widoki, wyzwalacze, funkcje, procedury, sekwencje, partycje, uprawnienia
    i komentarze nie są porównywane; raport je wymienia jako pominięte. Niczego nie pomijamy po cichu.
12. **[P] Skrypt niczego nie niszczy bez zgody.** Polecenia klasy `destructive` trafiają do skryptu jako
    komentarz z wyjaśnieniem, chyba że wywołujący wyraźnie na nie pozwoli. Biblioteka pisze skrypt; czy i kiedy
    go wykonać, decyduje wywołujący. Wykonanie skryptu na bazie jest osobną, małą funkcją, nie domyślnym
    zachowaniem.
13. **[P] Kolejność poleceń jest częścią wyniku.** Tabele wskazywane kluczem obcym powstają przed
    wskazującymi, klucze obce znikają przed tabelami, cykle rozcina się dodaniem klucza po utworzeniu tabel.
    MySQL nie cofa zmian schematu, więc skrypt dla MySQL nie udaje transakcji i raport to mówi; PostgreSQL
    i SQLite dostają transakcję.
14. **[U] Reguły rodziny go*go** (`~/.claude/CLAUDE.md`): czyste Go bez cgo, zależności tylko od wydanych,
    podpisanych tagów rodziny (dziś `goxmlgo` v0.6.0 do raportu; `goxsdgo` tylko w testach), wynik powtarzalny
    bajt w bajt, komunikaty po angielsku ze stałym kodem, wrogie wejście nie zawiesza i nie wywraca, czysty
    rodowód (`docs/provenance.md`).
15. **[P] Porównanie z innymi narzędziami.** Podobne narzędzia istnieją (lista w `docs/provenance.md`), więc
    reguła rodziny wymaga tabeli porównania z publicznym wsadem i metodologią. Instalacja cudzych narzędzi
    wymaga zgody właściciela, dlatego pomiar jest ostatnim etapem i czeka na odbiór; do tego czasu README ma
    tabelę zamiarów bez liczb.

## Do czego to posłuży (potrzeby goslogicgo, stan na 2026-12-23)

- **Start programu na istniejącej bazie.** Program ma schemat (plik) i bazę (serwer albo plik SQLite). Dziś
  porównuje tylko nazwy tabel i przy brakującej tabeli staje z błędem. Chce: listę różnic między schematem
  a żywą bazą, a z niej decyzję: bez różnic ruszam; same zmiany `safe` mogę wykonać; reszta wymaga człowieka.
- **Autor zmienił schemat.** Edytor (gostudiogo) chce pokazać, co się zmieniło między dwiema wersjami pliku,
  dać skrypt dla serwera i powiedzieć, których okien i skryptów zmiana dotyczy. Część o bazie da raport,
  część o oknach dołoży goslogicgo.
- **Import istniejącej bazy.** Czytnik skryptów już to robi w goslogicgo (`sqlimport`); po wydaniu
  gosqldiffgo goslogicgo ma korzystać z tutejszego czytnika i modelu, a swoją kopię usunąć. Dlatego czytnik
  ma przyjąć co najmniej to, co przyjmuje tamten (jego testy na skryptach Chinook i Sakila są miarą).
- **Pisanie `CREATE TABLE`.** goslogicgo pisze je dziś sam (`sqldb.Create`); docelowo to też stąd. Ustalenia,
  które tam wyszły na żywych serwerach i mają tu obowiązywać: na MySQL kolumna tekstowa w kluczu, `unique`
  albo indeksie potrzebuje długości (`VARCHAR(255)`), klucze obce są ograniczeniami tabeli (MySQL pomija
  `references` przy kolumnie), klucz nadawany przez bazę to `AUTO_INCREMENT`, w PostgreSQL `GENERATED BY
  DEFAULT AS IDENTITY`, w SQLite `INTEGER PRIMARY KEY`.

## Jak sprawdzamy

1. **Wzorce.** Para schematów (stary, nowy) i oczekiwany skrypt oraz raport dla każdego silnika, jako pliki
   w `testdata/`; zmiana wzorca wymaga flagi `-update` i przeglądu różnicy.
2. **Dowód na silniku.** Dla każdej pary: załóż bazę ze starego schematu, wykonaj wygenerowany skrypt, odczytaj
   schemat z bazy, porównaj z nowym: różnic ma nie być. To jest główny test poprawności. SQLite biegnie zawsze
   (sterownik w czystym Go w module narzędzi). MySQL i PostgreSQL biegną tylko ze zmienną środowiska z adresem
   serwera i tylko na bazach o nazwie zaczynającej się od `sqldiff_test_`, zakładanych i usuwanych przez test.
   **Uruchomienie na lokalnych serwerach właściciela wymaga jego zgody** (dla goslogicgo dał ją 2026-12-22
   tylko na bazy `slogic_test_…`); do odbioru testy serwerowe są napisane, ale biegną tylko na SQLite.
3. **Dane przeżywają.** W teście z danymi wiersze sprzed zmiany są po niej na miejscu (poza tym, co zmiana
   klasy `destructive` usuwa z definicji), także po przebudowie tabeli SQLite.
4. **Wrogie wejście.** Fuzzery czytnika skryptów i porównania; limity rozmiaru i zagnieżdżenia; czas liniowy.
5. **Powtarzalność.** Dwa przebiegi na tym samym wejściu dają ten sam wynik bajt w bajt, bez zależności od
   kolejności map.
6. **Wymagania.** Każde przyjęte wymaganie z `requirements/` ma test z `REQ:` (wzór:
   `goslogicgo/internal/project`).

## Kryteria gotowości v0.1.0

| # | Kryterium | Gdzie mierzone | ROADIE |
|---|---|---|---|
| K1 | Czytnik skryptów przyjmuje schematy Chinook i Sakila w trzech dialektach i wymienia wszystko, czego nie przeniósł | testy | R |
| K2 | Schemat odczytany z żywej bazy jest równy schematowi ze skryptu, z którego bazę założono (SQLite zawsze; MySQL i PostgreSQL po zgodzie właściciela) | testy na silniku | R |
| K3 | Dla każdej pary wzorców wykonanie skryptu daje bazę bez różnic względem nowego schematu, a dane przeżywają | testy na silniku | D |
| K4 | Każda zmiana ma klasę (`safe`, `data`, `destructive`) i stały kod; zmiany niszczące nie wykonują się bez zgody wywołującego | testy | D |
| K5 | Raport XML przechodzi własny XSD i zawiera wszystko, co ma lista różnic | testy z `goxsdgo` | O |
| K6 | Wynik bajt w bajt ten sam w dwóch przebiegach | testy | D |
| K7 | Wrogie wejście: kod błędu, bez paniki, limity; fuzzing co najmniej 24 h rdzenia na fuzzer | testy, stacje fuzzingu | I |
| K8 | Zależności tylko z rodziny, biblioteka bez sterowników i bez `net`, `os`, `os/exec`, `syscall`, `unsafe`, cgo | `TestImports`, CI | I |
| K9 | README według reguł rodziny; tabela porównania z metodologią albo, do czasu zgody na instalację cudzych narzędzi, tabela cech bez liczb | przegląd | O |
| K10 | goslogicgo może zastąpić swoje `sqlimport` i `sqldb.Create` tą biblioteką bez utraty testów | próba w kopii roboczej goslogicgo, bez commita tam | E |

## Czego nie robimy

Migracji danych (przepisywania wartości), wersjonowania migracji z tabelą historii, wycofywania zmian,
zmian bez przestoju na dużych tabelach, porównywania danych, innych silników. Każde z nich może być osobną
decyzją później.
