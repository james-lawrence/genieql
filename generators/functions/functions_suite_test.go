package functions_test

import (
	"flag"
	"os"
	"testing"

	"github.com/james-lawrence/genieql/internal/testx"
)

func TestMain(m *testing.M) {
	flag.Parse()
	testx.Logging()
	os.Exit(m.Run())
}
