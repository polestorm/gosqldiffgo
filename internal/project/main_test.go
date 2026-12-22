// Pakiet project trzyma testy całego repozytorium: pokrycie wymagań, układ katalogu głównego, zależności
// modułu. Testy działają w katalogu głównym repozytorium.
package project

import (
	"os"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if err := os.Chdir("../.."); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// readFile czyta plik tekstowy z końcami wierszy LF, także gdy git na Windows dał CRLF.
func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}
