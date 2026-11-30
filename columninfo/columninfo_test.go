package columninfo_test

import (
	"testing"
	"unicode"

	"github.com/james-lawrence/genieql"
	. "github.com/james-lawrence/genieql/columninfo"
	"github.com/james-lawrence/genieql/internal/transformx"
	"github.com/serenize/snaker"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
)

func TestRename(t *testing.T) {
	for _, c := range []struct {
		name     string
		column   genieql.ColumnInfo
		m        transform.Transformer
		expected string
	}{
		{
			"example 1 - lowercase",
			genieql.ColumnInfo{
				Name: "FOOBAR",
			},
			runes.Map(unicode.ToLower),
			"foobar",
		},
		{
			"example 2 - uppercase",
			genieql.ColumnInfo{
				Name: "foobar",
			},
			runes.Map(unicode.ToUpper),
			"FOOBAR",
		},
		{
			"example 3 - snakecase",
			genieql.ColumnInfo{
				Name: "FooBar",
			},
			transformx.Full(snaker.CamelToSnake),
			"foo_bar",
		},
		{
			"example 4 - camelcase",
			genieql.ColumnInfo{
				Name: "foo_bar",
			},
			transformx.Full(snaker.SnakeToCamel),
			"FooBar",
		},
		{
			"example 5 - quoted",
			genieql.ColumnInfo{
				Name: "foo",
			},
			transformx.Wrap("\""),
			"\"foo\"",
		},
		{
			"example 6 - prefixed",
			genieql.ColumnInfo{
				Name: "bar",
			},
			transformx.Prefix("foo."),
			"foo.bar",
		},
		{
			"example 7 - camel cased, quoted, prefixed",
			genieql.ColumnInfo{
				Name: "foo_bar",
			},
			transform.Chain(
				transformx.Full(snaker.SnakeToCamel),
				transformx.Wrap("\""),
				transformx.Prefix("\"prefix\"."),
			),
			"\"prefix\".\"FooBar\"",
		},
		{
			"example 8 - camelcase",
			genieql.ColumnInfo{
				Name: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			},
			transformx.Full(snaker.SnakeToCamel),
			"Aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, err := Rename(c.column, c.m)
			require.NoError(t, err)
			require.Equal(t, c.expected, r)
		})
	}
}
