package postgresql_test

import (
	"testing"

	. "github.com/james-lawrence/genieql/internal/postgresql"
	"github.com/stretchr/testify/require"
)

func TestQueriesInsert(t *testing.T) {
	for _, c := range []struct {
		name              string
		n                 int
		table, conflict   string
		columns, defaults []string
		query             string
	}{
		{"example 1", 1, "MyTable1", "", []string{"col1", "col2", "col3"}, []string{}, `INSERT INTO MyTable1 ("col1","col2","col3") VALUES ($1,$2,$3) RETURNING "col1","col2","col3"`},
		{"example 2", 1, "MyTable2", "", []string{"col1", "col2", "col3", "col4"}, []string{"col4"}, `INSERT INTO MyTable2 ("col1","col2","col3","col4") VALUES ($1,$2,$3,DEFAULT) RETURNING "col1","col2","col3","col4"`},
		{"example 3", 1, "MyTable2", "", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col3"}, `INSERT INTO MyTable2 ("col1","col2","col3","col4") VALUES (DEFAULT,$1,DEFAULT,$2) RETURNING "col1","col2","col3","col4"`},
		{"example 4", 3, "MyTable2", "", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col3"}, `INSERT INTO MyTable2 ("col1","col2","col3","col4") VALUES (DEFAULT,$1,DEFAULT,$2),(DEFAULT,$3,DEFAULT,$4),(DEFAULT,$5,DEFAULT,$6) RETURNING "col1","col2","col3","col4"`},
		{"example 5", 1, "MyTable2", "ON CONFLICT (id) DO UPDATE SET col1 = DEFAULT", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col3"}, `INSERT INTO MyTable2 ("col1","col2","col3","col4") VALUES (DEFAULT,$1,DEFAULT,$2) ON CONFLICT (id) DO UPDATE SET col1 = DEFAULT RETURNING "col1","col2","col3","col4"`},
		{"example 6", 3, "MyTable1", "", []string{"col1", "col2", "col3"}, []string{}, `INSERT INTO MyTable1 ("col1","col2","col3") VALUES ($1,$2,$3),($4,$5,$6),($7,$8,$9) RETURNING "col1","col2","col3"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.query, Insert(c.n, 0, c.table, c.conflict, c.columns, c.columns, c.defaults))
		})
	}
}

func TestQueriesSelect(t *testing.T) {
	for _, c := range []struct {
		name, table         string
		columns, predicates []string
		query               string
	}{
		{"example 1", "MyTable1", []string{"col1", "col2", "col3"}, []string{"col1"}, `SELECT "col1","col2","col3" FROM MyTable1 WHERE "col1" = $1`},
		{"example 2", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col2"}, `SELECT "col1","col2","col3","col4" FROM MyTable2 WHERE "col1" = $1 AND "col2" = $2`},
	} {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.query, Select(c.table, c.columns, c.predicates))
		})
	}
}

func TestQueriesUpdate(t *testing.T) {
	for _, c := range []struct {
		name, table         string
		columns, predicates []string
		query               string
	}{
		{"example 1", "MyTable1", []string{"col1", "col2", "col3"}, []string{"col1"}, `UPDATE MyTable1 SET "col1" = $1, "col2" = $2, "col3" = $3 WHERE "col1" = $4 RETURNING "col1","col2","col3"`},
		{"example 2", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col2"}, `UPDATE MyTable2 SET "col1" = $1, "col2" = $2, "col3" = $3, "col4" = $4 WHERE "col1" = $5 AND "col2" = $6 RETURNING "col1","col2","col3","col4"`},
		{"example 3", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{}, `UPDATE MyTable2 SET "col1" = $1, "col2" = $2, "col3" = $3, "col4" = $4 WHERE 't' RETURNING "col1","col2","col3","col4"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.query, Update(c.table, c.columns, c.predicates, c.columns))
		})
	}
}

func TestQueriesDelete(t *testing.T) {
	for _, c := range []struct {
		name, table         string
		columns, predicates []string
		query               string
	}{
		{"example 1", "MyTable1", []string{"col1", "col2", "col3"}, []string{"col1"}, `DELETE FROM MyTable1 WHERE "col1" = $1 RETURNING "col1","col2","col3"`},
		{"example 2", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{"col1", "col2"}, `DELETE FROM MyTable2 WHERE "col1" = $1 AND "col2" = $2 RETURNING "col1","col2","col3","col4"`},
		{"example 3", "MyTable2", []string{"col1", "col2", "col3", "col4"}, []string{}, `DELETE FROM MyTable2 WHERE 't' RETURNING "col1","col2","col3","col4"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.query, Delete(c.table, c.columns, c.predicates))
		})
	}
}
