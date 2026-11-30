package drivers_test

import (
	"flag"
	"os"
	"testing"

	"github.com/james-lawrence/genieql"
	"github.com/james-lawrence/genieql/internal/testx"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	flag.Parse()
	testx.Logging()
	os.Exit(m.Run())
}

func lookupDefinitionTest(lookup func(string) (genieql.ColumnDefinition, error)) func(t testing.TB, typs, exprs string, err error) {
	return func(t testing.TB, typename, exprs string, err error) {
		result, failure := lookup(typename)

		if err != nil {
			require.Error(t, failure)
		} else {
			require.NoError(t, failure)
		}

		require.Equal(t, exprs, result.ColumnType)
	}
}
