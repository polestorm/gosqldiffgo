# gosqldiffgo

Porównywanie schematów baz danych (SQLite, MySQL, PostgreSQL): lista zmian z oceną, skrypt `ALTER`, raport dla
innych narzędzi. Projekt rodziny go*go, przeznaczony do publikacji: obowiązują reguły wspólne
z `~/.claude/CLAUDE.md` (nie powtarzamy ich tutaj).

- Sesja: „SQLDIFF”. Katalog przygotowała 2026-12-23 sesja SLOGIC na zlecenie właściciela.
- Stan (2026-12-23): wydane **v0.1.0** (podpisany tag; właściciel zdecydował wydać przed końcem kampanii
  fuzzingu na kandydacie; kampania skończyła się tego samego dnia bez znalezisk, 24 h rdzenia na fuzzer:
  `docs/test-log.md`). Etapy 0–10 z `docs/roadmap.md` zrobione. Pakiety `schema`,
  `sqlread`, `diff`, `ddl`, `livedb`, `report`; moduły `cmd/sqldiff`, `tools/enginetest`, `tools/xsdcheck`.
  Dowód na silniku: SQLite 3.53.3, a od zgody właściciela z 2026-12-23 także lokalny MySQL 9.6.0
  i PostgreSQL 19.0 (`SQLDIFF_TEST_MYSQL='root@tcp(127.0.0.1:3306)/'`,
  `SQLDIFF_TEST_POSTGRES="postgres://$USER@127.0.0.1:5432/postgres"`).
  Zacznij od `docs/roadmap.md`, `docs/adr/0002-library-design.md`, `docs/adr/open-questions.md`,
  `docs/testing.md`, `docs/test-log.md`.
- Testy modułów pobocznych: `cd tools/enginetest && GOPROXY=off go test .`, tak samo `tools/xsdcheck`
  i `cmd/sqldiff`. Wzorce odświeża `go test ./... -update` w module głównym.
- Biblioteka jest niezależna od sform i slogic (ADR 0001 pkt 1). Sąsiedzi: `../goslogicgo` (sesja SLOGIC,
  pierwszy odbiorca; jej pakiety `sqlimport`, `schema`, `sqldb` to punkt wyjścia i wolno je czytać oraz
  kopiować, bo to nasz własny kod), `../gostudiogo` (sesja STUDIO), `../gosformgo` (sesja SFORM). Cudzych
  repozytoriów nie zmieniamy i niczego w nich nie commitujemy; potrzeby zgłaszamy ich sesjom.
- Decyzje oznaczone [U] w ADR są właściciela; [P] to propozycje, na których wolno budować, ale każdą trzymamy
  w jednym miejscu kodu, żeby dała się zmienić przy odbiorze. Nowe wątpliwości trafiają do
  `docs/adr/open-questions.md` razem z tym, co przyjęto tymczasowo. Pracy nie zatrzymujemy pytaniem do
  właściciela, jeśli da się przyjąć rozsądne ustalenie tymczasowe.
- Sterowniki baz tylko w osobnych modułach w `tools/` i `cmd/`, nigdy w bibliotece. Używamy wersji, które są
  już w lokalnej pamięci modułów (`modernc.org/sqlite` v1.56.0, `github.com/go-sql-driver/mysql` v1.11.0,
  `github.com/jackc/pgx/v5` v5.13.0), z `GOPROXY=off`; niczego nowego nie pobieramy bez zgody właściciela.
- Testy na lokalnych serwerach MySQL i PostgreSQL właściciela: zgoda z 2026-12-23, wyłącznie na bazy
  `sqldiff_test_…`, które test sam zakłada i usuwa. Na tych serwerach są jego bazy: niczego innego nie
  czytamy ani nie zmieniamy. SQLite (plik w katalogu tymczasowym
  albo pamięć) wolno zawsze.
- Cudze narzędzia do porównywania schematów uruchamiamy tylko jako czarne skrzynki i nigdy nie czytamy ich
  kodu (`docs/provenance.md`). Zainstalowane za zgodą właściciela z 2026-12-23: Atlas, sqldef, Skeema (Homebrew),
  migra (pip); kolejne wymagają nowej zgody.
- Fuzzing tylko według reguł wspólnych: krótkie sprawdzenie lokalnie (do 2 minut, `-parallel 2`), kampanie
  przez `fuzzboard submit`; stacji M4 nie wybieramy.
- Nowy kod błędu trafia do `docs/errors.md`; pilnuje tego test (do założenia w etapie 0).
- Po edycji dokumentu jedno zdanie, co zapisano, bez diffów. Pytania o decyzje po jednym, od najważniejszego.

## Odstępstwa od reguł wspólnych

- Commit lokalny po każdym skończonym etapie, bez pytania (interpretacja sesji SLOGIC polecenia właściciela
  z 2026-12-23: „niech praca będzie wykonana bez mojej ingerencji”; do potwierdzenia przy odbiorze). Przed
  commitem `gofmt`, `go vet ./...`, `go test ./...`, także w modułach `tools/` i `cmd/`.
- Zdalne repozytorium: prywatne `github.com/polestorm/gosqldiffgo`, założone 2026-12-23 za zgodą właściciela
  („tak załóż, wypchnij podpisz”: repozytorium, push gałęzi `main` i podpisany tag `v0.1.0`). Tag stawiamy po
  ukończonych 24 h rdzenia obu fuzzerów na kandydacie. Upublicznienie i kolejne wydania to osobne decyzje.
  GitHub Actions nie ruszyły (2026-12-23: konto ma zablokowane przebiegi przez rozliczenia), więc Linux
  i Windows sprawdza na razie tylko `GOOS=… go vet` lokalnie i kampania fuzzingu na P16 (linux/amd64).
- Tabela porównania z konkurencją jest od 2026-12-23 (zgoda właściciela na instalację Atlas, sqldef, Skeema,
  migra jako czarnych skrzynek): program `tools/compare`, metoda `docs/methodology.md`, surowy wynik
  `docs/comparison-raw.txt`. Liczb w README nie poprawiamy ręcznie: po zmianie kodu, wersji albo metody
  powtarzamy przebieg. migra jest w środowisku Pythona poza repozytorium (przepis w metodologii).
