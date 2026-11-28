package parserkit

import (
	"path/filepath"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/osfile"
)

func TestATableReaderKeepsItsFirstError(t *testing.T) {
	database, err := OpenDatabase(&input.Artifact{}, filepath.Join("..", "sqlitefile", "testdata", "sites.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	reader := NewTableReader(database)
	if rows := reader.Rows("itemtable", "key"); len(rows) == 0 || reader.Err() != nil {
		t.Fatalf("Rows() = %d rows, %v; want the table's rows", len(rows), reader.Err())
	}
	if rows := reader.Rows("absent", "key"); rows != nil || reader.Err() != nil {
		t.Errorf("Rows(absent) = %d rows, %v; want none and no error", len(rows), reader.Err())
	}
	if rows := reader.Rows("ItemTable", "no_such_column"); rows != nil || reader.Err() == nil {
		t.Fatalf("Rows() ordered by a missing column = %d rows, %v; want none and an error", len(rows),
			reader.Err())
	}
	if rows, table := reader.Rows("ItemTable", "key"), reader.Table("ItemTable"); rows != nil || table != nil {
		t.Errorf("after a failure Rows() = %d rows and Table() = %v, want nothing", len(rows), table)
	}
}

func TestATableReaderOfADamagedSchemaReadsNothing(t *testing.T) {
	data, err := osfile.ReadFile(filepath.Join("..", "sqlitefile", "testdata", "sites.db"))
	if err != nil {
		t.Fatal(err)
	}
	// Byte 100 is the kind of the schema's first b-tree page; 0 is none.
	data[100] = 0
	path := filepath.Join(t.TempDir(), "damaged.db")
	if err := osfile.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	database, err := OpenDatabase(&input.Artifact{}, path)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	reader := NewTableReader(database)
	if rows := reader.Rows("ItemTable", "key"); rows != nil || reader.Err() == nil {
		t.Errorf("Rows() = %d rows, %v; want none and the schema's error", len(rows), reader.Err())
	}
}
