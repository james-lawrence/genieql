package sqlite3_test

import (
	"database/sql"
	"os"
	"testing"

	"github.com/james-lawrence/genieql"
	"github.com/james-lawrence/genieql/internal/drivers"
	. "github.com/james-lawrence/genieql/internal/sqlite3"
	"github.com/james-lawrence/genieql/internal/testx"
	"github.com/stretchr/testify/require"
)

func newDialect(t *testing.T) genieql.Dialect {
	dbfile, err := os.CreateTemp(t.TempDir(), "sqllite.*")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, dbfile.Close()) })

	db, err := sql.Open("sqlite3", dbfile.Name())
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec("CREATE TABLE example (id integer not null primary key, name text)")
	require.NoError(t, err)

	return NewDialect(db)
}

type selectCase struct {
	name       string
	table      string
	columns    []string
	predicates []string
	query      string
}

func TestDialectInsert(t *testing.T) {
	for _, c := range []struct {
		name, table, conflict string
		columns, defaults     []string
		query                 string
	}{
		{"example 1", "MyTable1", "", []string{"col1", "col2", "col3"}, []string{}, "INSERT INTO MyTable1 (col1,col2,col3) VALUES ($1,$2,$3)"},
		{"example 2", "MyTable2", "", []string{"col1", "col2", "col3", "col4"}, []string{"col4"}, "INSERT INTO MyTable2 (col1,col2,col3,col4) VALUES ($1,$2,$3,DEFAULT)"},
		{"example 3", "MyTable2", "", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col3"}, "INSERT INTO MyTable2 (col1,col2,col3,col4) VALUES (DEFAULT,$1,DEFAULT,$2)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dialect := newDialect(t)
			require.Equal(t, c.query, dialect.Insert(1, 0, c.table, c.conflict, c.columns, c.columns, c.defaults))
		})
	}
}

func TestDialectSelect(t *testing.T) {
	for _, c := range []selectCase{
		{"example 1", "MyTable1", []string{"col1", "col2", "col3"}, []string{"col1"}, "SELECT col1,col2,col3 FROM MyTable1 WHERE col1 = $1"},
		{"example 2", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col2"}, "SELECT col1,col2,col3,col4 FROM MyTable2 WHERE col1 = $1 AND col2 = $2"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dialect := newDialect(t)
			require.Equal(t, c.query, dialect.Select(c.table, c.columns, c.predicates))
		})
	}
}

func TestDialectUpdate(t *testing.T) {
	for _, c := range []selectCase{
		{"example 1", "MyTable1", []string{"col1", "col2", "col3"}, []string{"col1"}, "UPDATE MyTable1 SET col1 = $1, col2 = $2, col3 = $3 WHERE col1 = $4"},
		{"example 2", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col2"}, "UPDATE MyTable2 SET col1 = $1, col2 = $2, col3 = $3, col4 = $4 WHERE col1 = $5 AND col2 = $6"},
		{"example 3", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{}, "UPDATE MyTable2 SET col1 = $1, col2 = $2, col3 = $3, col4 = $4 WHERE 't'"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dialect := newDialect(t)
			require.Equal(t, c.query, dialect.Update(c.table, c.columns, c.predicates, c.columns))
		})
	}
}

func TestDialectDelete(t *testing.T) {
	for _, c := range []selectCase{
		{"example 1", "MyTable1", []string{"col1", "col2", "col3"}, []string{"col1"}, "DELETE FROM MyTable1 WHERE col1 = $1"},
		{"example 2", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col2"}, "DELETE FROM MyTable2 WHERE col1 = $1 AND col2 = $2"},
		{"example 3", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{}, "DELETE FROM MyTable2 WHERE 't'"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dialect := newDialect(t)
			require.Equal(t, c.query, dialect.Delete(c.table, c.columns, c.predicates))
		})
	}
}

func TestDialectColumnInformationForTable(t *testing.T) {
	t.Skip("pending")
	dialect := newDialect(t)
	driver := testx.Must(genieql.LookupDriver(drivers.StandardLib))
	columnInfo, err := dialect.ColumnInformationForTable(driver, "example")
	require.NoError(t, err)
	require.ElementsMatch(t, []genieql.ColumnInfo{
		{Name: "id", Definition: genieql.ColumnDefinition{Nullable: false, PrimaryKey: true, Type: "integer"}},
		{Name: "name", Definition: genieql.ColumnDefinition{Nullable: true, PrimaryKey: false, Type: "text"}},
	}, columnInfo)
}

func TestDialectColumnInformationForQuery(t *testing.T) {
	t.Skip("pending")
	dialect := newDialect(t)
	driver := testx.Must(genieql.LookupDriver(drivers.StandardLib))
	columnInfo, err := dialect.ColumnInformationForQuery(driver, "SELECT id,name FROM example")
	require.NoError(t, err)
	require.ElementsMatch(t, []genieql.ColumnInfo{
		{Name: "id", Definition: genieql.ColumnDefinition{Nullable: true, PrimaryKey: false, Type: "INT"}},
		{Name: "name", Definition: genieql.ColumnDefinition{Nullable: true, PrimaryKey: false, Type: "TEXT"}},
	}, columnInfo)
}
