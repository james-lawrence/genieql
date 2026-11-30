package ginterp_test

import (
	"go/ast"
	"go/token"
	"testing"

	"github.com/james-lawrence/genieql/astcodec"
	"github.com/james-lawrence/genieql/astutil"
	"github.com/james-lawrence/genieql/genieqltest"
	. "github.com/james-lawrence/genieql/ginterp"

	"bytes"
	"io"

	"github.com/james-lawrence/genieql/internal/membufx"
	"github.com/james-lawrence/genieql/internal/testx"
	"github.com/stretchr/testify/require"
)

func TestBatchInsert(t *testing.T) {
	rowsScanner := &ast.FuncDecl{
		Name: ast.NewIdent("NewExampleScannerStatic"),
		Type: astutil.MustParseExpr(token.NewFileSet(), "func(rows *sql.Rows, err error) ExampleScanner").(*ast.FuncType),
	}

	config := DialectConfig1()
	ctx, err := genieqltest.GeneratorContext(config)
	require.NoError(t, err)

	for _, c := range []struct {
		name string
		in   InsertBatch
		out  io.Reader
	}{
		{
			"example 1 - batch insert",
			NewBatchInsert(
				ctx,
				"BatchInsertExample1",
				nil,
				astutil.Field(astutil.Expr("context.Context"), ast.NewIdent("ctx")),
				astutil.Field(astutil.Expr("sqlx.Queryer"), ast.NewIdent("q")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
				rowsScanner,
			).Into("foo"),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/insert.batch/example.1.go"))),
		},
		{
			"example 2 - batch insert n = 2",
			NewBatchInsert(
				ctx,
				"BatchInsertExample1",
				nil,
				astutil.Field(astutil.Expr("context.Context"), ast.NewIdent("ctx")),
				astutil.Field(astutil.Expr("sqlx.Queryer"), ast.NewIdent("q")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
				rowsScanner,
			).Into("foo").Batch(2),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/insert.batch/example.2.go"))),
		},
		{
			"example 3 - batch insert n = 10",
			NewBatchInsert(
				ctx,
				"BatchInsertExample1",
				nil,
				astutil.Field(astutil.Expr("context.Context"), ast.NewIdent("ctx")),
				astutil.Field(astutil.Expr("sqlx.Queryer"), ast.NewIdent("q")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
				rowsScanner,
			).Into("foo").Batch(10),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/insert.batch/example.3.go"))),
		},
		{
			"example 4 - batch insert conflict",
			NewBatchInsert(
				ctx,
				"BatchInsertExample1",
				nil,
				astutil.Field(astutil.Expr("context.Context"), ast.NewIdent("ctx")),
				astutil.Field(astutil.Expr("sqlx.Queryer"), ast.NewIdent("q")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("s")),
				rowsScanner,
			).Into("foo").Conflict("ON CONFLICT id = {s.A}").Batch(2),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/insert.batch/example.4.go"))),
		},
		{
			"example 5 - schema-qualified table",
			NewBatchInsert(
				ctx,
				"BatchInsertExample1",
				nil,
				astutil.Field(astutil.Expr("context.Context"), ast.NewIdent("ctx")),
				astutil.Field(astutil.Expr("sqlx.Queryer"), ast.NewIdent("q")),
				astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("a")),
				rowsScanner,
			).Into("schema", "foo"),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/insert.batch/example.5.go"))),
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
