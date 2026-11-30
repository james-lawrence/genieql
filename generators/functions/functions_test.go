package functions_test

import (
	"fmt"
	"go/ast"
	"os"
	"testing"

	"github.com/james-lawrence/genieql"
	"github.com/james-lawrence/genieql/astcodec"
	"github.com/james-lawrence/genieql/astutil"
	"github.com/james-lawrence/genieql/genieqltest"
	_ "github.com/james-lawrence/genieql/internal/drivers"
	_ "github.com/james-lawrence/genieql/internal/postgresql"
	"github.com/james-lawrence/genieql/internal/testx"

	. "github.com/james-lawrence/genieql/generators/functions"

	"github.com/stretchr/testify/require"
)

// compiler consumes a definition and returns a function declaration node.
type compiler interface {
	Compile(Definition) (*ast.FuncDecl, error)
}

func TestQueryFunctions(t *testing.T) {
	rowsScanner := &ast.FuncDecl{
		Name: ast.NewIdent("NewExampleScannerStatic"),
		Type: &ast.FuncType{
			Params: &ast.FieldList{
				List: []*ast.Field{
					astutil.Field(astutil.Expr("*sql.Rows"), ast.NewIdent("rows")),
					astutil.Field(astutil.Expr("error"), ast.NewIdent("err")),
				},
			},
			Results: &ast.FieldList{
				List: []*ast.Field{astutil.Field(ast.NewIdent("ExampleScanner"))},
			},
		},
	}

	uniqueScanner := &ast.FuncDecl{
		Name: ast.NewIdent("NewExampleScannerStaticRow"),
		Type: &ast.FuncType{
			Params: &ast.FieldList{
				List: []*ast.Field{
					astutil.Field(astutil.Expr("*sql.Row"), ast.NewIdent("row")),
				},
			},
			Results: &ast.FieldList{
				List: []*ast.Field{astutil.Field(ast.NewIdent("ExampleScanner"))},
			},
		},
	}

	for _, c := range []struct {
		name    string
		fixture string
		d       Definition
		c       compiler
	}{
		{"example 1 - basic function", ".fixtures/output1.go", New("example1", &ast.FuncType{
			Params: &ast.FieldList{
				List: []*ast.Field{
					astutil.Field(ast.NewIdent("int"), ast.NewIdent("arg1")),
				},
			},
		}), Query{
			Query:   astutil.StringLiteral("SELECT * FROM example WHERE id = $1"),
			Queryer: astutil.Expr("sqlx.Queryer"),
			Scanner: rowsScanner,
		}},
		{"example 2 - reserved words for parameter", ".fixtures/output2.go", New("example2", &ast.FuncType{
			Params: &ast.FieldList{
				Opening: 1,
				List: []*ast.Field{
					astutil.Field(ast.NewIdent("int"), ast.NewIdent("default")),
					astutil.Field(ast.NewIdent("int"), ast.NewIdent("q")),
					astutil.Field(ast.NewIdent("int"), ast.NewIdent("query")),
				},
				Closing: 1,
			},
		}), Query{
			Query:   astutil.StringLiteral("SELECT * FROM example WHERE id = $1"),
			Queryer: astutil.Expr("sqlx.Queryer"),
			Scanner: rowsScanner,
		}},
		{"example 3 - unique row scanners", ".fixtures/output3.go", New("example3", &ast.FuncType{
			Params: &ast.FieldList{
				Opening: 1,
				List: []*ast.Field{
					astutil.Field(ast.NewIdent("int"), ast.NewIdent("arg1")),
				},
				Closing: 1,
			},
		}), Query{
			Query:   astutil.StringLiteral("SELECT * FROM example WHERE id = $1"),
			Queryer: astutil.Expr("sqlx.Queryer"),
			Scanner: uniqueScanner,
		}},
		{"example 4 - custom query function", ".fixtures/output4.go", New("example4", &ast.FuncType{
			Params: &ast.FieldList{
				Opening: 1,
				List: []*ast.Field{
					astutil.Field(ast.NewIdent("int"), ast.NewIdent("arg1")),
				},
				Closing: 1,
			},
		}), Query{
			Query:           astutil.StringLiteral("SELECT * FROM example WHERE id = $1"),
			ContextField:    astutil.Field(ast.NewIdent("context.Context"), ast.NewIdent("ctx")),
			Queryer:         astutil.Expr("sqlx.Queryer"),
			QueryerFunction: ast.NewIdent("QueryRowContext"),
			Scanner:         uniqueScanner,
		}},
		{"example 5 - context row function", ".fixtures/output5.go", New("example5", &ast.FuncType{
			Params: &ast.FieldList{
				Opening: 1,
				List: []*ast.Field{
					astutil.Field(ast.NewIdent("int"), ast.NewIdent("arg1")),
				},
				Closing: 1,
			},
		}), Query{
			Query:        astutil.StringLiteral("SELECT * FROM example WHERE id = $1"),
			ContextField: astutil.Field(ast.NewIdent("context.Context"), ast.NewIdent("ctx")),
			Queryer:      astutil.Expr("sqlx.Queryer"),
			Scanner:      uniqueScanner,
		}},
		{"example 6 - context rows function", ".fixtures/output6.go", New("example6", &ast.FuncType{
			Params: &ast.FieldList{
				Opening: 1,
				List: []*ast.Field{
					astutil.Field(ast.NewIdent("int"), ast.NewIdent("arg1")),
				},
				Closing: 1,
			},
		}), Query{
			Query:        astutil.StringLiteral("SELECT * FROM example WHERE id = $1"),
			ContextField: astutil.Field(ast.NewIdent("context.Context"), ast.NewIdent("ctx")),
			Queryer:      astutil.Expr("sqlx.Queryer"),
			Scanner:      rowsScanner,
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			n, err := c.c.Compile(c.d)
			require.NoError(t, err)
			generated, err := astutil.Print(n)
			require.NoError(t, err)
			generated, err = astcodec.Format(
				fmt.Sprintln("package example\n\n", generated),
			)
			require.NoError(t, err)

			expected, err := os.ReadFile(c.fixture)
			require.NoError(t, err)
			require.Equal(t, string(expected), generated)
		})
	}
}

func TestColumnUsageFilter(t *testing.T) {
	config := genieqltest.DialectPSQL()
	ctx := testx.Must(genieqltest.GeneratorContext(config))

	for _, c := range []struct {
		name, query, expected string
		usage                 int
		cmap                  []genieql.ColumnMap
	}{
		{"Example 1 - single field used from middle of cmap", "SELECT * FROM foo WHERE id = {a.field2}", "SELECT * FROM foo WHERE id = $1", 1, []genieql.ColumnMap{genieqltest.NewColumnMap(ctx.Driver, "int", "a", "field1"), genieqltest.NewColumnMap(ctx.Driver, "int", "a", "field2"), genieqltest.NewColumnMap(ctx.Driver, "int", "a", "field3")}},
		{"Example 1 - multie fields referenced", "SELECT * FROM foo WHERE id = {a.field2} AND id = {a.field5}", "SELECT * FROM foo WHERE id = $1 AND id = $2", 2, []genieql.ColumnMap{genieqltest.NewColumnMap(ctx.Driver, "int", "a", "field1"), genieqltest.NewColumnMap(ctx.Driver, "int", "a", "field2"), genieqltest.NewColumnMap(ctx.Driver, "int", "a", "field3"), genieqltest.NewColumnMap(ctx.Driver, "int", "a", "field4"), genieqltest.NewColumnMap(ctx.Driver, "int", "a", "field5"), genieqltest.NewColumnMap(ctx.Driver, "int", "a", "field6")}},
	} {
		t.Run(c.name, func(t *testing.T) {
			transformedq, usedcolumns := ColumnUsageFilter(
				ctx,
				c.query,
				c.cmap...,
			)
			require.Equal(t, c.expected, transformedq)
			require.Len(t, usedcolumns, c.usage)
		})
	}
}
