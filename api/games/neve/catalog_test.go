package neve

import (
	"bytes"
	"os"
	"testing"
)

const catalogFile = "../../../web/src/lib/games/neve/catalogo.json"

// The site ships the catalog with its code. After changing a table, write it again with
// UPDATE_WEB=1 go test ./games/neve -run Catalog.
func TestCatalogInStep(t *testing.T) {
	want, err := catalogJSON()
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("UPDATE_WEB") != "" {
		if err := os.WriteFile(catalogFile, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(catalogFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), want) {
		t.Fatal("catalogo.json is out of date: run UPDATE_WEB=1 go test ./games/neve -run Catalog")
	}
}
