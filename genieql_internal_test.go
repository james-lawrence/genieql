package genieql

import (
	"go/ast"
	"testing"

	"github.com/james-lawrence/genieql/astutil"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/transform"
)

func TestMapColumns(t *testing.T) {
	for _, c := range []struct {
		name               string
		matched, unmatched []ColumnInfo
		fields             []*ast.Field
		aliaser            transform.Transformer
	}{
		{
			"no matches",
			[]ColumnInfo{},
			[]ColumnInfo{{Name: "column1"}, {Name: "column2"}, {Name: "column3"}},
			[]*ast.Field{},
			AliasStrategyLowercase,
		},
		{
			"single exact match",
			[]ColumnInfo{{Name: "column1"}},
			[]ColumnInfo{{Name: "column2"}, {Name: "column3"}},
			[]*ast.Field{
				astutil.Field(ast.NewIdent("int"), ast.NewIdent("column1")),
			},
			AliasStrategyLowercase,
		},
		{
			"single aliased match",
			[]ColumnInfo{{Name: "created_at"}},
			[]ColumnInfo{{Name: "column2"}, {Name: "column3"}},
			[]*ast.Field{
				astutil.Field(ast.NewIdent("int"), ast.NewIdent("CreatedAt")),
			},
			AliasStrategyCamelcase,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			columns := append(append([]ColumnInfo{}, c.matched...), c.unmatched...)
			mcolumns, munmatched := mapInfo(columns, c.fields, c.aliaser)
			require.Equal(t, c.matched, mcolumns)
			require.Equal(t, c.unmatched, munmatched)
		})
	}
}
