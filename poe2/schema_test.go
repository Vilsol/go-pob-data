package poe2

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/Vilsol/go-pob-data/extractor"
)

// Every column a row type reads is a column of each PoE2 version's schema, so a column the schema renames
// or moves fails here instead of decoding as zero.
func TestRowColumnsInSchema(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "data", "*", "schema.min.json"))
	if err != nil {
		t.Fatal(err)
	}
	var versions []string
	for _, path := range paths {
		version := filepath.Base(filepath.Dir(path))
		game, err := extractor.GameOf(version)
		if err != nil {
			t.Fatal(err)
		}
		if game != extractor.PoE2 {
			continue
		}
		versions = append(versions, version)
		t.Run(version, func(t *testing.T) {
			columns, err := extractor.SchemaColumnNames(path, extractor.PoE2)
			if err != nil {
				t.Fatal(err)
			}
			for table, rt := range Tables {
				if columns[table] == nil {
					t.Errorf("%s has no %s", version, table)
					continue
				}
				for _, missing := range extractor.MissingColumns(rt, columns[table], earlierColumns[table]) {
					if _, ok := droppedColumns[table][missing]; !ok {
						t.Errorf("%s %s.%s", version, table, missing)
					}
				}
			}
		})
	}
	if !slices.Contains(versions, "0.5") {
		t.Fatalf("no PoE2 schema among %v", paths)
	}
}
