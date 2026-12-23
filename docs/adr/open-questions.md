# Pytania otwarte

Pytania, których sesja nie rozstrzyga sama. Przy każdym stoi, co przyjęto tymczasowo, żeby praca nie stała.

| # | Pytanie | Przyjęte tymczasowo |
|---|---|---|
| 1 | Czy testy mogą biec na lokalnym MySQL i PostgreSQL właściciela, na bazach `sqldiff_test_…` zakładanych i usuwanych przez test? | **Rozstrzygnięte 2026-12-23: właściciel zgodził się** („tak, oczywiście”). Testy biegną na lokalnych serwerach wyłącznie w bazach `sqldiff_test_<pid>_<n>`. |
| 2 | Czy wolno zainstalować cudze narzędzia (Atlas, sqldef, Skeema, migra) jako czarne skrzynki do porównania? | **Rozstrzygnięte 2026-12-23: właściciel się zgodził.** Zainstalowane i zmierzone: Atlas, sqldef, Skeema, migra (`docs/methodology.md`, `docs/comparison-raw.txt`). |
| 3 | Wskazówki przemianowania: czy autor ma móc powiedzieć „kolumna A to dawna B”, a jeśli tak, to gdzie (plik obok schematu, komentarz w skrypcie, argument)? | Brak wskazówek; para usunięcie plus dodanie z adnotacją „możliwe przemianowanie” w raporcie. |
| 4 | Klasy zmian `safe` / `data` / `destructive`: czy podział i nazwy są dobre? | Jak w ADR 0001 pkt 4. |
| 5 | Zmiany niszczące w skrypcie: komentarz (jak przyjęto) czy osobny drugi skrypt? | Komentarz z wyjaśnieniem. Właściciel 2026-12-23: wynik to skrypt do samodzielnego uruchomienia plus osobny plik z całością zmian dla innych narzędzi (jest: raport XML), „chyba że jeden plik ALTER z komentarzami naszego dialektu”. Jest jedno i drugie; do rozstrzygnięcia, czy stała postać komentarzy ma być opisana jako kontrakt. |
| 6 | Czy porównanie między silnikami (skrypt MySQL kontra baza PostgreSQL) jest potrzebne w pierwszej wersji? | Tak, na typach neutralnych. |
| 7 | MariaDB jako czwarty cel. | Poza zakresem. |
| 8 | Zdalne repozytorium na GitHubie (prywatne) i pierwszy push. | Tylko commity lokalne. |
| 9 | Przeniesienie czytnika i pisania DDL z goslogicgo tutaj: kiedy goslogicgo ma przejść na tę bibliotekę (wymaga wydanego, podpisanego tagu)? | Po v0.1.0; do tego czasu goslogicgo ma własną kopię. |
| 10 | Warunki `check` odczytane z MySQL i PostgreSQL są przepisane przez serwer (nawiasy, rzutowania, `in` jako `= ANY`). Czy przy porównaniu z żywą bazą ufać nazwie ograniczenia? | Domyślnie porównujemy treść po uproszczeniu (ADR 0002 pkt 11); wywołujący może włączyć `diff.Options.CheckByName`. Bez zgody na testy na serwerach (pytanie 1) nie da się sprawdzić, ile fałszywych różnic zostaje. |
| 11 | Atrybuty spoza modelu (`COLLATE`, komentarze, `ON UPDATE`, opcje tabeli, warunek indeksu częściowego w PostgreSQL i MySQL) są zachowywane, ale ich zmiana nie trafia na listę zmian. Czy któreś mają wejść do modelu w v0.1? | **Rozstrzygnięte 2026-12-23 przez właściciela:** `COLLATE` kolumny i warunek indeksu częściowego są porównywane (ADR 0002 pkt 6, DIFF-008); komentarze, `CHARACTER SET`, `ON UPDATE` i opcje tabeli zostają zachowywane i nieporównywane. |
| 12 | SQLite od 3.53.0 ma `ALTER TABLE … ALTER COLUMN … SET/DROP NOT NULL`. Czy skrypt ma z tego korzystać, a jeśli tak, to od jakiej najmniejszej wersji silnika u odbiorcy? | **Rozstrzygnięte 2026-12-23 przez właściciela i zrobione:** wersja SQLite rozstrzyga (`ddl.Options.SQLiteVersion`, `-sqlite-version`; ADR 0002 pkt 17). Do potwierdzenia zostaje jedno: gdy wersji nie podano, skrypt przebudowuje tabelę (działa wszędzie). |
| 13 | Skrypt dla SQLite włącza na czas przebudowy `PRAGMA legacy_alter_table=ON` i na końcu go wyłącza. Połączenie, które pracowało z tym trybem włączonym, po skrypcie ma go wyłączony. Czy `livedb.Apply` ma go odczytywać i przywracać tak jak klucze obce? | Nie przywraca; tryb domyślnie jest wyłączony, a skrypt mówi o tym w komentarzu. |
| 14 | Odczyt z MySQL i PostgreSQL (`livedb`) oraz skrypty dla tych silników nie były uruchomione na serwerze (pytanie 1). Sprawdza je tylko udawany sterownik i wzorce tekstu. | **Nieaktualne od 2026-12-23:** testy serwerowe przechodzą na MySQL 9.6.0 i PostgreSQL 19.0 (`docs/testing.md`). |
| 15 | Czy biblioteka ma też czytać raport z XML (`report.Parse`)? | Nie: odbiorca w Go dostaje strukturę `report.Report`, inne narzędzia mają schemat XSD. |
| 16 | Czy polecenie `sqldiff` ma umieć wykonać skrypt na bazie (`-apply`)? | **Rozstrzygnięte 2026-12-23 przez właściciela:** `sqldiff` niczego nie zmienia, tylko czyta; daje raport i skrypt do samodzielnego uruchomienia. |
