package parserkit

import "github.com/seanthegeek/doubleagent/internal/sqlitefile"

// Tables answers which tables a database holds, matching a name as SQL
// matches a table name: ASCII letters in any case, so a table the schema
// spells Messages is the messages table. The zero Tables holds none.
type Tables struct {
	database *sqlitefile.Database
}

// TablesOf reads the schema of database and returns its tables, or the
// error reading the schema met.
func TablesOf(database *sqlitefile.Database) (Tables, error) {
	if _, err := database.HasTable(""); err != nil {
		return Tables{}, err
	}
	return Tables{database: database}, nil
}

// Has reports whether the database holds a table called name. The schema
// was read without error when the Tables was made, and the database keeps
// what it read, so asking again meets no error.
func (t Tables) Has(name string) bool {
	if t.database == nil {
		return false
	}
	found, err := t.database.HasTable(name)
	return err == nil && found
}

// TableReader reads the tables of one database. It reads the schema once,
// when it is made, and keeps the first error a read meets, after which
// every read gives nothing, so a parser that reads every table before it
// emits a row reports one problem for a database that fails midway.
type TableReader struct {
	database *sqlitefile.Database
	tables   Tables
	err      error
}

// NewTableReader returns the reader of database; an error reading the
// schema is its first error.
func NewTableReader(database *sqlitefile.Database) *TableReader {
	reader := &TableReader{database: database}
	reader.tables, reader.err = TablesOf(database)
	return reader
}

// Err returns the first error a read met, nil when none did.
func (r *TableReader) Err() error {
	return r.err
}

// Table returns the table called name, nil when the database lacks it or a
// read has failed.
func (r *TableReader) Table(name string) *sqlitefile.Table {
	if r.err != nil || !r.tables.Has(name) {
		return nil
	}
	table, err := r.database.Table(name)
	if err != nil {
		r.err = err
		return nil
	}
	return table
}

// Rows returns every row of the table called name ordered by the column
// order, then by rowid; a table the database lacks gives none, and so does
// every read after a failure.
func (r *TableReader) Rows(name, order string) []sqlitefile.Row {
	table := r.Table(name)
	if table == nil {
		return nil
	}
	rows, err := table.Select().OrderBy(order, "rowid").All()
	if err != nil {
		r.err = err
		return nil
	}
	return rows
}
