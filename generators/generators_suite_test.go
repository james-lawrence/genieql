package generators_test

import (
	"database/sql"
	"flag"
	"os"
	"testing"

	"github.com/james-lawrence/genieql/internal/sqlxtest"
	"github.com/james-lawrence/genieql/internal/testx"
)

var (
	DB     *sql.DB
	dbname string
)

func TestMain(m *testing.M) {
	flag.Parse()
	testx.Logging()
	dbname, DB = sqlxtest.NewPostgresql(sqlxtest.TemplateDatabaseName)
	code := m.Run()
	DB.Close()
	sqlxtest.DestroyPostgresql(sqlxtest.TemplateDatabaseName, dbname)
	os.Exit(code)
}
