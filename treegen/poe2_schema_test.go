package treegen

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Vilsol/go-pob-data/extractor"
)

// poe2Reads are the row type each loadTable call of the PoE2 generator decodes, by table: the element type
// of the field it fills, of gameData2 (loadGameData2's d) or artData2 (loadArtData2's a).
func poe2Reads(t *testing.T) map[string][]reflect.Type {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("treegen", "poe2*.go"))
	if err != nil {
		t.Fatal(err)
	}
	holders := map[string]reflect.Type{"d": reflect.TypeFor[gameData2](), "a": reflect.TypeFor[artData2]()}
	reads := map[string][]reflect.Type{}
	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if id, ok := call.Fun.(*ast.Ident); !ok || id.Name != "loadTable" {
				return true
			}
			pos := fset.Position(call.Pos())
			lit, ok := call.Args[1].(*ast.BasicLit)
			dst, isAddr := call.Args[2].(*ast.UnaryExpr)
			if !ok || !isAddr {
				t.Errorf("%s: loadTable without a literal table and a field address", pos)
				return true
			}
			sel, ok := dst.X.(*ast.SelectorExpr)
			var holder reflect.Type
			if ok {
				if id, isIdent := sel.X.(*ast.Ident); isIdent {
					holder = holders[id.Name]
				}
			}
			if holder == nil {
				t.Errorf("%s: loadTable into something other than a field of d or a", pos)
				return true
			}
			field, ok := holder.FieldByName(sel.Sel.Name)
			if !ok {
				t.Errorf("%s: %s has no field %s", pos, holder.Name(), sel.Sel.Name)
				return true
			}
			table, _ := strconv.Unquote(lit.Value)
			if !slices.Contains(reads[table], field.Type.Elem()) {
				reads[table] = append(reads[table], field.Type.Elem())
			}
			return true
		})
	}
	return reads
}

// Every column the PoE2 generator reads is a column of each PoE2 version's schema, so a column the schema
// renames or moves fails here and not only when the live patch's tree is generated.
func TestPoE2ColumnsInSchema(t *testing.T) {
	reads := poe2Reads(t)
	if len(reads["PassiveSkills"]) == 0 {
		t.Fatalf("no PassiveSkills read among %d tables", len(reads))
	}
	paths, err := filepath.Glob(filepath.Join("data", "*", "schema.min.json"))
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
			for table, types := range reads {
				if columns[table] == nil {
					t.Errorf("%s has no %s", version, table)
					continue
				}
				for _, rt := range types {
					for _, missing := range extractor.MissingColumns(rt, columns[table], earlierColumns[rt]) {
						if !slices.Contains(laterColumns[rt][missing], version) {
							t.Errorf("%s %s.%s (%s)", version, table, missing, rt.Name())
						}
					}
				}
			}
		})
	}
	if !slices.Contains(versions, "0.5") {
		t.Fatalf("no PoE2 schema among %v", paths)
	}
}
