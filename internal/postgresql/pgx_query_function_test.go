package postgresql_test

import (
	"bytes"
	"go/ast"
	"go/build"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/james-lawrence/genieql"
	"github.com/james-lawrence/genieql/astcodec"
	"github.com/james-lawrence/genieql/astutil"
	"github.com/james-lawrence/genieql/generators"
	"github.com/james-lawrence/genieql/internal/drivers"
	"github.com/james-lawrence/genieql/internal/testx"

	. "github.com/james-lawrence/genieql/internal/postgresql"

	"github.com/stretchr/testify/require"
)

func TestQueryFunction(t *testing.T) {
	pkg := &build.Package{
		Name: "example",
		Dir:  ".fixtures",
		GoFiles: []string{
			"example.go",
		},
	}

	config := genieql.MustReadConfiguration(
		genieql.ConfigurationOptionLocation(
			filepath.Join("..", "..", genieql.RelDir(), "default.config"),
		),
		genieql.ConfigurationOptionDialect(Dialect),
	)

	driver := testx.Must(genieql.LookupDriver(drivers.PGX))

	exampleScanner := &ast.FuncDecl{
		Name: ast.NewIdent("StaticExampleScanner"),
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
	exampleRowScanner := &ast.FuncDecl{
		Name: ast.NewIdent("StaticExampleRowScanner"),
		Type: &ast.FuncType{
			Params: &ast.FieldList{
				List: []*ast.Field{
					astutil.Field(astutil.Expr("*sql.Row"), ast.NewIdent("row")),
				},
			},
			Results: &ast.FieldList{
				List: []*ast.Field{astutil.Field(ast.NewIdent("ExampleRowScanner"))},
			},
		},
	}

	for _, c := range []struct {
		name, fixture string
		options       []generators.QueryFunctionOption
	}{
		{"example 1 - net.IPNet rows scanner", ".fixtures/functions-query/output1.go", []generators.QueryFunctionOption{generators.QFOName("queryFunction1"), generators.QFOSharedParameters(astutil.Field(astutil.SelExpr("net", "IPNet"), ast.NewIdent("a"))), generators.QFOScanner(exampleScanner), generators.QFOQueryer("q", astutil.SelExpr("sqlx", "Queryer"))}},
		{"example 2 - net.IPNet row scanner", ".fixtures/functions-query/output2.go", []generators.QueryFunctionOption{generators.QFOName("queryFunction2"), generators.QFOSharedParameters(astutil.Field(astutil.SelExpr("net", "IPNet"), ast.NewIdent("a"))), generators.QFOScanner(exampleRowScanner), generators.QFOQueryer("q", astutil.SelExpr("sqlx", "Queryer"))}},
	} {
		t.Run(c.name, func(t *testing.T) {
			buffer := bytes.NewBuffer([]byte{})
			formatted := bytes.NewBuffer([]byte{})

			ctx := generators.Context{
				Configuration:  config,
				CurrentPackage: pkg,
				FileSet:        token.NewFileSet(),
				Dialect:        NewDialect(DB),
				Driver:         driver,
			}
			buffer.WriteString("package example\n\n")
			require.NoError(t, generators.NewQueryFunction(ctx, c.options...).Generate(buffer))
			buffer.WriteString("\n")

			require.NoError(t, astcodec.FormatOutput(formatted, buffer.Bytes()))

			expected, err := os.ReadFile(c.fixture)
			require.NoError(t, err)
			require.Equal(t, string(expected), formatted.String())
		})
	}
}
