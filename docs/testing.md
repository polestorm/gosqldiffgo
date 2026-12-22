# Testy i pomiary

Po każdym etapie dopisujemy tu datowany wiersz: co sprawdzono, na
jakim commicie, jakim poleceniem i z jakim wynikiem.

## Warstwy

Opis w [ADR 0001](adr/0001-scope-and-acceptance.md), rozdział „Jak sprawdzamy”.

## Pomiary

| Data | Commit | Co | Polecenie | Wynik |
|---|---|---|---|---|
| 2026-12-23 | `a282599` | etapy 0 i 1: układ repozytorium, pokrycie wymagań, model, czytnik na korpusie Chinook i Sakila (6 skryptów, wzorce w `sqlread/testdata/golden`) | `go test ./...` (Go 1.26.6, darwin/arm64) | 3 pakiety, wszystkie testy przechodzą |
