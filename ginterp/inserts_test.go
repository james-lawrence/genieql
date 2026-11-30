package ginterp_test

import (
	"bytes"
	"go/ast"
	"go/token"
	"io"
	"testing"

	"github.com/james-lawrence/genieql/astcodec"
	"github.com/james-lawrence/genieql/astutil"
	"github.com/james-lawrence/genieql/genieqltest"
	. "github.com/james-lawrence/genieql/ginterp"
	"github.com/james-lawrence/genieql/internal/membufx"
	"github.com/james-lawrence/genieql/internal/testx"

	"github.com/stretchr/testify/require"
)

func TestInsert(t *testing.T) {
	rowsScanner := &ast.FuncDecl{
		Name: ast.NewIdent("NewExampleScannerStatic"),
		Type: astutil.MustParseExpr(token.NewFileSet(), "func(rows *sql.Rows, err error) ExampleScanner").(*ast.FuncType),
	}
	config := DialectConfig1()
	ctx, err := genieqltest.GeneratorContext(config)
	require.NoError(t, err)

	for _, c := range []struct {
		name string
		in   Insert
		out  io.Reader
	}{
		{
			"example 1 - basic insert",
			NewInsert(
				ctx,
				"InsertExample1",
				&ast.CommentGroup{
					List: []*ast.Comment{
						{Text: "// Basic Insert Example"},
					},
				},
				rowsScanner,
				astutil.Field(astutil.Expr("context.Context"), ast.NewIdent("ctx")),
				astutil.Field(astutil.Expr("sqlx.Queryer"), ast.NewIdent("q")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
			).Into("foo"),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/inserts/example.1.go"))),
		},
		{
			"example 2 - ignored fields",
			NewInsert(
				ctx,
				"InsertExample2",
				nil,
				rowsScanner,
				astutil.Field(astutil.Expr("context.Context"), ast.NewIdent("ctx")),
				astutil.Field(astutil.Expr("sqlx.Queryer"), ast.NewIdent("q")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
			).Into("foo").Ignore("a"),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/inserts/example.2.go"))),
		},
		{
			"example 3 - default fields",
			NewInsert(
				ctx,
				"InsertExample3",
				nil,
				rowsScanner,
				astutil.Field(astutil.Expr("context.Context"), ast.NewIdent("ctx")),
				astutil.Field(astutil.Expr("sqlx.Queryer"), ast.NewIdent("q")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
			).Into("foo").Default("a"),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/inserts/example.3.go"))),
		},
		{
			"example 4 - mix of ignored and default fields",
			NewInsert(
				ctx,
				"InsertExample4",
				nil,
				rowsScanner,
				astutil.Field(astutil.Expr("context.Context"), ast.NewIdent("ctx")),
				astutil.Field(astutil.Expr("sqlx.Queryer"), ast.NewIdent("q")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
			).Into("foo").Ignore("a").Default("b"),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/inserts/example.4.go"))),
		},
		{
			"example 5 - allow upserts",
			NewInsert(
				ctx,
				"InsertExample5",
				nil,
				rowsScanner,
				astutil.Field(astutil.Expr("context.Context"), ast.NewIdent("ctx")),
				astutil.Field(astutil.Expr("sqlx.Queryer"), ast.NewIdent("q")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
			).Into("foo").Ignore("a").Default("b").Conflict("ON CONFLICT c = {a.C}"),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/inserts/example.5.go"))),
		},
		{
			"example 6 - additional parameters",
			NewInsert(
				ctx,
				"InsertExample6",
				nil,
				rowsScanner,
				astutil.Field(astutil.Expr("context.Context"), ast.NewIdent("ctx")),
				astutil.Field(astutil.Expr("sqlx.Queryer"), ast.NewIdent("q")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
				astutil.Field(ast.NewIdent("int"), ast.NewIdent("id")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
			).Into("foo").Ignore("a").Default("b").Conflict("ON CONFLICT id = {id} AND c = {a.C}"),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/inserts/example.6.go"))),
		},
		{
			"example 7 - schema-qualified table",
			NewInsert(
				ctx,
				"InsertExample7",
				&ast.CommentGroup{
					List: []*ast.Comment{
						{Text: "// Schema-qualified Insert Example"},
					},
				},
				rowsScanner,
				astutil.Field(astutil.Expr("context.Context"), ast.NewIdent("ctx")),
				astutil.Field(astutil.Expr("sqlx.Queryer"), ast.NewIdent("q")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
			).Into("schema", "foo"),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/inserts/example.7.go"))),
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			var (
				b         = bytes.NewBufferString("package example\n")
				formatted = bytes.NewBufferString("")
			)

			require.NoError(t, c.in.Generate(b))
			require.NoError(t, astcodec.FormatOutput(formatted, b.Bytes()))
			require.Equal(t, testx.IOString(c.out), formatted.String())
		})
	}
}
