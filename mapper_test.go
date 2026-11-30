package genieql_test

import (
	"go/ast"
	"testing"

	. "github.com/james-lawrence/genieql"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/transform"

	"github.com/james-lawrence/genieql/astutil"
)

func TestMapFieldToColumn(t *testing.T) {
	for _, c := range []struct {
		name    string
		column  string
		field   *ast.Field
		aliaser transform.Transformer
	}{
		{
			"example 1 - simple match",
			"column1",
			astutil.Field(ast.NewIdent("int"), ast.NewIdent("Column1")),
			AliasStrategyCamelcase,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			matchFound := MapFieldToNativeType(ColumnInfo{Name: c.column}, c.field, c.aliaser)
			require.NotNil(t, matchFound)
		})
	}
}
