package compiler_test

import (
	"flag"
	"os"
	"testing"

	_ "github.com/duckdb/duckdb-go/v2"
	"github.com/james-lawrence/genieql/internal/testx"
)

func TestMain(m *testing.M) {
	flag.Parse()
	testx.Logging()
	os.Exit(m.Run())
}
