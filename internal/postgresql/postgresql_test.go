package postgresql_test

import (
	"testing"

	"github.com/james-lawrence/genieql"
	"github.com/james-lawrence/genieql/internal/drivers"
	. "github.com/james-lawrence/genieql/internal/postgresql"
	"github.com/james-lawrence/genieql/internal/testx"
	"github.com/stretchr/testify/require"
)

var statDatabaseColumns = []string{
	"active_time",
	"blk_read_time",
	"blk_write_time",
	"blks_hit",
	"blks_read",
	"checksum_failures",
	"checksum_last_failure",
	"conflicts",
	"datid",
	"datname",
	"deadlocks",
	"idle_in_transaction_time",
	"numbackends",
	"parallel_workers_launched",
	"parallel_workers_to_launch",
	"session_time",
	"sessions",
	"sessions_abandoned",
	"sessions_fatal",
	"sessions_killed",
	"stats_reset",
	"temp_bytes",
	"temp_files",
	"tup_deleted",
	"tup_fetched",
	"tup_inserted",
	"tup_returned",
	"tup_updated",
	"xact_commit",
	"xact_rollback",
}

func TestDialect(t *testing.T) {
	driver := testx.Must(genieql.LookupDriver(drivers.PGX))

	t.Run("should return the columns in the query in sorted order", func(t *testing.T) {
		info, err := NewDialect(DB).ColumnInformationForQuery(
			driver,
			"SELECT xact_rollback, conflicts, blks_read, blks_hit FROM pg_stat_database",
		)
		require.NoError(t, err)
		require.Equal(t, []string{"blks_hit", "blks_read", "conflicts", "xact_rollback"}, genieql.ColumnInfoSet(info).ColumnNames())
	})

	t.Run("should return the columns in the table in the sorted order", func(t *testing.T) {
		info, err := NewDialect(DB).ColumnInformationForTable(driver, "pg_stat_database")
		require.NoError(t, err)
		require.Equal(t, statDatabaseColumns, genieql.ColumnInfoSet(info).ColumnNames())
	})

	t.Run("should support schema-qualified table names", func(t *testing.T) {
		info, err := NewDialect(DB).ColumnInformationForTable(driver, `"pg_catalog"."pg_stat_database"`)
		require.NoError(t, err)
		require.Equal(t, statDatabaseColumns, genieql.ColumnInfoSet(info).ColumnNames())
	})

	t.Run("should support insert queries", func(t *testing.T) {
		q := NewDialect(DB).Insert(1, 0, "table", "", []string{"c1", "c2", "c2"}, []string{"c1", "c2", "c2"}, []string{"c1"})
		require.Equal(t, `INSERT INTO table ("c1","c2","c2") VALUES (DEFAULT,$1,$2) RETURNING "c1","c2","c2"`, q)
	})

	t.Run("should support select queries", func(t *testing.T) {
		q := NewDialect(DB).Select("table", []string{"c1", "c2", "c2"}, []string{"c1"})
		require.Equal(t, `SELECT "c1","c2","c2" FROM table WHERE "c1" = $1`, q)
	})

	t.Run("should support update queries", func(t *testing.T) {
		q := NewDialect(DB).Update("table", []string{"c1", "c2", "c2"}, []string{"c1"}, []string{"c1", "c2", "c2"})
		require.Equal(t, `UPDATE table SET "c1" = $1, "c2" = $2, "c2" = $3 WHERE "c1" = $4 RETURNING "c1","c2","c2"`, q)
	})

	t.Run("should support delete queries", func(t *testing.T) {
		q := NewDialect(DB).Delete("table", []string{"c1", "c2", "c2"}, []string{"c1"})
		require.Equal(t, `DELETE FROM table WHERE "c1" = $1 RETURNING "c1","c2","c2"`, q)
	})
}
