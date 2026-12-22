# Pytania otwarte

Pytania, których sesja nie rozstrzyga sama. Przy każdym stoi, co przyjęto tymczasowo, żeby praca nie stała.

| # | Pytanie | Przyjęte tymczasowo |
|---|---|---|
| 1 | Czy testy mogą biec na lokalnym MySQL i PostgreSQL właściciela, na bazach `sqldiff_test_…` zakładanych i usuwanych przez test? | Nie biegną; są napisane i czekają na zmienną środowiska. |
| 2 | Czy wolno zainstalować cudze narzędzia (Atlas, sqldef, Skeema, migra) jako czarne skrzynki do porównania? | Nie instalujemy; README ma tabelę zamiarów bez liczb. |
| 3 | Wskazówki przemianowania: czy autor ma móc powiedzieć „kolumna A to dawna B”, a jeśli tak, to gdzie (plik obok schematu, komentarz w skrypcie, argument)? | Brak wskazówek; para usunięcie plus dodanie z adnotacją „możliwe przemianowanie” w raporcie. |
| 4 | Klasy zmian `safe` / `data` / `destructive`: czy podział i nazwy są dobre? | Jak w ADR 0001 pkt 4. |
| 5 | Zmiany niszczące w skrypcie: komentarz (jak przyjęto) czy osobny drugi skrypt? | Komentarz z wyjaśnieniem. |
| 6 | Czy porównanie między silnikami (skrypt MySQL kontra baza PostgreSQL) jest potrzebne w pierwszej wersji? | Tak, na typach neutralnych. |
| 7 | MariaDB jako czwarty cel. | Poza zakresem. |
| 8 | Zdalne repozytorium na GitHubie (prywatne) i pierwszy push. | Tylko commity lokalne. |
| 9 | Przeniesienie czytnika i pisania DDL z goslogicgo tutaj: kiedy goslogicgo ma przejść na tę bibliotekę (wymaga wydanego, podpisanego tagu)? | Po v0.1.0; do tego czasu goslogicgo ma własną kopię. |
| 10 | Warunki `check` odczytane z MySQL i PostgreSQL są przepisane przez serwer (nawiasy, rzutowania, `in` jako `= ANY`). Czy przy porównaniu z żywą bazą ufać nazwie ograniczenia? | Domyślnie porównujemy treść po uproszczeniu (ADR 0002 pkt 11); wywołujący może włączyć `diff.Options.CheckByName`. Bez zgody na testy na serwerach (pytanie 1) nie da się sprawdzić, ile fałszywych różnic zostaje. |
| 11 | Atrybuty spoza modelu (`COLLATE`, komentarze, `ON UPDATE`, opcje tabeli, warunek indeksu częściowego w PostgreSQL i MySQL) są zachowywane, ale ich zmiana nie trafia na listę zmian. Czy któreś mają wejść do modelu w v0.1? | Nie wchodzą (ADR 0002 pkt 6); README mówi o tym wprost. |
