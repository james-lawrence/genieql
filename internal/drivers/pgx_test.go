package drivers_test

import (
	"errors"
	"testing"

	"github.com/james-lawrence/genieql"
	. "github.com/james-lawrence/genieql/internal/drivers"
	"github.com/james-lawrence/genieql/internal/testx"
	"github.com/stretchr/testify/require"
)

func TestPGXRegisterDriver(t *testing.T) {
	testx.Must(genieql.LookupDriver(PGX))
}

func TestPGXLookupType(t *testing.T) {
	testfn := lookupDefinitionTest(testx.Must(genieql.LookupDriver(PGX)).LookupType)
	for _, c := range []struct {
		name, typename, expected string
		err                      error
	}{
		{"example 1 - unimplemented", "rune", "", errors.New("failed")},
		{"example 2 - unimplemented", "*rune", "", errors.New("failed")},
		{"example 3 - float32", "float32", "pgtype.Float4", nil},
		{"example 4 - *float32", "*float32", "pgtype.Float4", nil},
		{"example 5 - float64", "float64", "pgtype.Float8", nil},
		{"example 6 - *float64", "*float64", "pgtype.Float8", nil},
		{"example 7 - string", "string", "pgtype.Text", nil},
		{"example 8 - *string", "*string", "pgtype.Text", nil},
		{"example 9 - int16", "int16", "pgtype.Int2", nil},
		{"example 10 - *int16", "*int16", "pgtype.Int2", nil},
		{"example 11 - int32", "int32", "pgtype.Int4", nil},
		{"example 12 - *int32", "*int32", "pgtype.Int4", nil},
		{"example 13 - int64", "int64", "pgtype.Int8", nil},
		{"example 14 - *int64", "*int64", "pgtype.Int8", nil},
		{"example 15 - bool", "bool", "pgtype.Bool", nil},
		{"example 16 - *bool", "*bool", "pgtype.Bool", nil},
		{"example 17 - time.Time", "time.Time", "pgtype.Timestamptz", nil},
		{"example 18 - *time.Time", "*time.Time", "pgtype.Timestamptz", nil},
		{"example 19 - *[]string", "*[]string", "pgtype.TextArray", nil},
		{"example 20 - pgtype.TextArray", "pgtype.TextArray", "pgtype.TextArray", nil},
		{"example 21 - pgtype.Timestamp", "pgtype.Timestamp", "pgtype.Timestamp", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			testfn(t, c.typename, c.expected, c.err)
		})
	}
}

func TestPGXIntegerNativeTypes(t *testing.T) {
	driver, err := genieql.LookupDriver(PGX)
	require.NoError(t, err)

	tests := []struct {
		lookup string
		native string
		column string
	}{
		{"pgtype.Int2", "int16", "pgtype.Int2"},
		{"pgtype.Int4", "int32", "pgtype.Int4"},
		{"pgtype.Int8", "int64", "pgtype.Int8"},
		{"pgtype.Int2Array", "[]int16", "pgtype.Int2Array"},
		{"pgtype.Int4Array", "[]int32", "pgtype.Int4Array"},
		{"pgtype.Int8Array", "[]int64", "pgtype.Int8Array"},
		{"int16", "int16", "pgtype.Int2"},
		{"*int16", "int16", "pgtype.Int2"},
		{"int32", "int32", "pgtype.Int4"},
		{"*int32", "int32", "pgtype.Int4"},
		{"int64", "int64", "pgtype.Int8"},
		{"*int64", "int64", "pgtype.Int8"},
		{"[]int16", "[]int16", "pgtype.Int2Array"},
		{"*[]int16", "[]int16", "pgtype.Int2Array"},
		{"[]int32", "[]int32", "pgtype.Int4Array"},
		{"*[]int32", "[]int32", "pgtype.Int4Array"},
		{"[]int64", "[]int64", "pgtype.Int8Array"},
		{"*[]int64", "[]int64", "pgtype.Int8Array"},
		{"int", "int", "pgtype.Int8"},
		{"[]int", "[]int", "pgtype.Int8Array"},
	}

	for _, tc := range tests {
		t.Run(tc.lookup, func(t *testing.T) {
			d, err := driver.LookupType(tc.lookup)
			require.NoError(t, err)
			require.Equal(t, tc.native, d.Native)
			require.Equal(t, tc.column, d.ColumnType)
		})
	}
}
