package sqlite3_test

import (
	"database/sql"
	"os"
	"testing"

	// load in the sqllite driver.
	_ "github.com/mattn/go-sqlite3"

	. "github.com/james-lawrence/genieql/internal/sqlite3"
	"github.com/stretchr/testify/require"
)

func TestQueriesInsert(t *testing.T) {
	for _, c := range []struct {
		name, table       string
		columns, defaults []string
		query             string
	}{
		{"example 1", "MyTable1", []string{"col1", "col2", "col3"}, []string{}, "INSERT INTO MyTable1 (col1,col2,col3) VALUES ($1,$2,$3)"},
		{"example 2", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{"col4"}, "INSERT INTO MyTable2 (col1,col2,col3,col4) VALUES ($1,$2,$3,DEFAULT)"},
		{"example 3", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col3"}, "INSERT INTO MyTable2 (col1,col2,col3,col4) VALUES (DEFAULT,$1,DEFAULT,$2)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.query, Insert(1, 0, c.table, "", c.columns, c.defaults))
		})
	}
}

func TestQueriesSelect(t *testing.T) {
	for _, c := range []selectCase{
		{"example 1", "MyTable1", []string{"col1", "col2", "col3"}, []string{"col1"}, "SELECT col1,col2,col3 FROM MyTable1 WHERE col1 = $1"},
		{"example 2", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col2"}, "SELECT col1,col2,col3,col4 FROM MyTable2 WHERE col1 = $1 AND col2 = $2"},
	} {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.query, Select(c.table, c.columns, c.predicates))
		})
	}
}

func TestQueriesUpdate(t *testing.T) {
	for _, c := range []selectCase{
		{"example 1", "MyTable1", []string{"col1", "col2", "col3"}, []string{"col1"}, "UPDATE MyTable1 SET col1 = $1, col2 = $2, col3 = $3 WHERE col1 = $4"},
		{"example 2", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col2"}, "UPDATE MyTable2 SET col1 = $1, col2 = $2, col3 = $3, col4 = $4 WHERE col1 = $5 AND col2 = $6"},
		{"example 3", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{}, "UPDATE MyTable2 SET col1 = $1, col2 = $2, col3 = $3, col4 = $4 WHERE 't'"},
	} {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.query, Update(c.table, c.columns, c.predicates))
		})
	}
}

func TestQueriesDelete(t *testing.T) {
	for _, c := range []selectCase{
		{"example 1", "MyTable1", []string{"col1", "col2", "col3"}, []string{"col1"}, "DELETE FROM MyTable1 WHERE col1 = $1"},
		{"example 2", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col2"}, "DELETE FROM MyTable2 WHERE col1 = $1 AND col2 = $2"},
		{"example 3", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{}, "DELETE FROM MyTable2 WHERE 't'"},
	} {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.query, Delete(c.table, c.columns, c.predicates))
		})
	}
}

func newDB(t *testing.T) *sql.DB {
	dbfile, err := os.CreateTemp(t.TempDir(), "sqllite.*")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, dbfile.Close()) })

	db, err := sql.Open("sqlite3", dbfile.Name())
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec("CREATE TABLE example (id integer not null primary key, name text)")
	require.NoError(t, err)
	return db
}

func TestQueriesShouldBeValid(t *testing.T) {
	t.Run("should be able to select", func(t *testing.T) {
		db := newDB(t)
		var id int
		query := Select("example", []string{"id"}, []string{"name"})
		require.ErrorIs(t, db.QueryRow(query, "foo").Scan(&id), sql.ErrNoRows)
	})

	t.Run("should be able to insert", func(t *testing.T) {
		db := newDB(t)
		var id int

		query := Insert(1, 0, "example", "", []string{"id", "name"}, []string{})
		_, err := db.Exec(query, 1, "foo")
		require.NoError(t, err)
		_, err = db.Exec(query, 2, "bar")
		require.NoError(t, err)
		query = Select("example", []string{"id"}, []string{"name"})
		require.NoError(t, db.QueryRow(query, "foo").Scan(&id))
		require.Equal(t, 1, id)
	})

	t.Run("should be able to update", func(t *testing.T) {
		db := newDB(t)
		var name string

		query := Insert(1, 0, "example", "", []string{"id", "name"}, []string{})
		_, err := db.Exec(query, 1, "foo")
		require.NoError(t, err)

		query = Select("example", []string{"name"}, []string{"id"})
		require.NoError(t, db.QueryRow(query, 1).Scan(&name))
		require.Equal(t, "foo", name)

		query = Update("example", []string{"name"}, []string{"id"})
		_, err = db.Exec(query, "bar", 1)
		require.NoError(t, err)

		query = Select("example", []string{"name"}, []string{"id"})
		require.NoError(t, db.QueryRow(query, 1).Scan(&name))
		require.Equal(t, "bar", name)
	})

	t.Run("should be able to delete", func(t *testing.T) {
		db := newDB(t)
		var id int

		query := Insert(1, 0, "example", "", []string{"id", "name"}, []string{})
		_, err := db.Exec(query, 1, "foo")
		require.NoError(t, err)

		query = Select("example", []string{"id"}, []string{"id"})
		require.NoError(t, db.QueryRow(query, 1).Scan(&id))
		require.Equal(t, 1, id)

		query = Delete("example", []string{}, []string{"id"})
		_, err = db.Exec(query, 1)
		require.NoError(t, err)

		query = Select("example", []string{"id"}, []string{"id"})
		require.ErrorIs(t, db.QueryRow(query, 1).Scan(&id), sql.ErrNoRows)
	})
}
