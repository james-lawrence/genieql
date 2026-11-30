package generators_test

import (
	"bytes"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/james-lawrence/genieql"

	"github.com/james-lawrence/genieql/astcodec"
	"github.com/james-lawrence/genieql/astutil"
	"github.com/james-lawrence/genieql/buildx"
	"github.com/james-lawrence/genieql/dialects"
	"github.com/james-lawrence/genieql/internal/drivers"
	_ "github.com/james-lawrence/genieql/internal/postgresql"

	. "github.com/james-lawrence/genieql/generators"

	"github.com/stretchr/testify/require"
)

func TestQueryFunctions(t *testing.T) {
	bctx := build.Default
	bctx.Dir = "."

	pkg := &build.Package{
		Name:       "example",
		Dir:        ".fixtures",
		ImportPath: "./.fixtures",
		GoFiles: []string{
			"example.go",
		},
	}

	configuration := genieql.MustConfiguration(
		genieql.NewConfiguration(
			genieql.ConfigurationOptionLocation(
				filepath.Join(".", ".fixtures", genieql.RelDir(), "generators-test.config"),
			),
		),
	)

	driver, err := genieql.LookupDriver(drivers.StandardLib)
	require.NoError(t, err)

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
		name, prototype, fixture string
		options                  []QueryFunctionOption
	}{
		{"example 1 - with static query function", "package example; type queryFunction1 func(q sqlx.Queryer, arg1 int) StaticExampleScanner", ".fixtures/functions-query/output1.go", []QueryFunctionOption{QFOBuiltinQueryFromString(`SELECT * FROM example WHERE id = $1`)}},
		{"example 2 - with static query function", `package example
// genieql.options: query-literal=SELECT * FROM example WHERE id = $1
type queryFunction1 func(q sqlx.Queryer, arg1 int) StaticExampleScanner`, ".fixtures/functions-query/output1.go", nil},
		{"example 3 - allow provided query parameter", "package example; type queryFunction2 func(q sqlx.Queryer, arg1 int) StaticExampleScanner", ".fixtures/functions-query/output2.go", nil},
		{"example 4 - alternate scanner function support", "package example; type queryFunction3 func(q sqlx.Queryer, arg1 int) StaticExampleRowScanner", ".fixtures/functions-query/output3.go", nil},
		{"example 5 - ellipsis support", "package example; type queryFunction4 func(q sqlx.Queryer, params ...interface{}) StaticExampleRowScanner", ".fixtures/functions-query/output4.go", nil},
		{"example 6 - normalized parameter names", "package example; type queryFunction5 func(q sqlx.Queryer, UUIDArgument int, CamelcaseArgument int, snakecase_argument int, UPPERCASE_ARGUMENT int, lowercase_argument int) StaticExampleRowScanner", ".fixtures/functions-query/output5.go", nil},
		{"example 7 - structure parameter", "package example; type queryFunction8 func(q sqlx.Queryer, arg1 StructA) StaticExampleScanner", ".fixtures/functions-query/output8.go", nil},
		{"example 8 - structure pointer parameter", "package example; type queryFunction9 func(q sqlx.Queryer, arg1 *StructA) StaticExampleScanner", ".fixtures/functions-query/output9.go", nil},
		{"example 9 - parameter named query", `package example
// genieql.options: query-literal=SELECT * FROM example WHERE id = $1
type queryFunction10 func(q sqlx.Queryer, query int) StaticExampleScanner`, ".fixtures/functions-query/output10.go", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			buffer := bytes.NewBuffer([]byte{})
			formatted := bytes.NewBuffer([]byte{})
			ctx := Context{
				Build:          buildx.Clone(bctx),
				Configuration:  configuration,
				CurrentPackage: pkg,
				FileSet:        token.NewFileSet(),
				Dialect:        dialects.Test{},
				Driver:         driver,
			}

			file, err := parser.ParseFile(ctx.FileSet, "prototypes.go", c.prototype, parser.ParseComments)
			require.NoError(t, err)

			buffer.WriteString("package example\n\n")
			for _, decl := range genieql.FindTypes(file) {
				gen := genieql.MultiGenerate(NewQueryFunctionFromGenDecl(ctx, decl, c.options...)...)
				require.NoError(t, gen.Generate(buffer))
			}
			buffer.WriteString("\n")

			require.NoError(t, astcodec.FormatOutput(formatted, buffer.Bytes()))

			expected, err := os.ReadFile(c.fixture)
			require.NoError(t, err)
			require.Equal(t, string(expected), formatted.String())
		})
	}

	for _, c := range []struct {
		name, prototype, fixture string
		options                  []QueryFunctionOption
	}{
		{"example 1 - should handle a basic literal query", `package example; func queryFunction1(q sqlx.Queryer, arg1 int) StaticExampleScanner {
	const query = ` + "`SELECT * FROM example WHERE id = $1`" + `
	return nil
}`, ".fixtures/functions-query/output1.go", nil},
		{"example 2 - should handle a query referenced by an ident query", `package example; func queryFunction6(q sqlx.Queryer, arg1 int) StaticExampleScanner {
	var query = HelloWorld
	return nil
}`, ".fixtures/functions-query/output6.go", nil},
		{"example 3 - should handle a query referencing another package ident.", `package example; func queryFunction7(q sqlx.Queryer, arg1 int) StaticExampleScanner {
	var query = mypkg.HelloWorld
	return nil
}`, ".fixtures/functions-query/output7.go", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			buffer := bytes.NewBuffer([]byte{})
			formatted := bytes.NewBuffer([]byte{})
			ctx := Context{
				Configuration:  configuration,
				CurrentPackage: pkg,
				FileSet:        token.NewFileSet(),
				Dialect:        dialects.Test{},
				Driver:         driver,
			}

			file, err := parser.ParseFile(ctx.FileSet, "prototypes.go", c.prototype, parser.ParseComments)
			require.NoError(t, err)

			buffer.WriteString("package example\n\n")
			for _, decl := range genieql.FindFunc(file) {
				gen := NewQueryFunctionFromFuncDecl(ctx, decl, c.options...)
				require.NoError(t, gen.Generate(buffer))
			}
			buffer.WriteString("\n")

			require.NoError(t, astcodec.FormatOutput(formatted, buffer.Bytes()))

			expected, err := os.ReadFile(c.fixture)
			require.NoError(t, err)
			require.Equal(t, string(expected), formatted.String())
		})
	}

	for _, c := range []struct {
		name, fixture string
		options       []QueryFunctionOption
	}{
		{"example 1", ".fixtures/functions-query/output1.go", []QueryFunctionOption{QFOName("queryFunction1"), QFOSharedParameters(astutil.Field(ast.NewIdent("int"), ast.NewIdent("arg1"))), QFOScanner(exampleScanner), QFOQueryer("q", astutil.MustParseExpr(token.NewFileSet(), "sqlx.Queryer")), QFOBuiltinQueryFromString("SELECT * FROM example WHERE id = $1")}},
		{"example 2", ".fixtures/functions-query/output2.go", []QueryFunctionOption{QFOName("queryFunction2"), QFOSharedParameters(astutil.Field(ast.NewIdent("int"), ast.NewIdent("arg1"))), QFOScanner(exampleScanner), QFOQueryer("q", astutil.MustParseExpr(token.NewFileSet(), "sqlx.Queryer")), QFOQueryerFunction(ast.NewIdent("Query"))}},
		{"example 3 - use alternate scanner", ".fixtures/functions-query/output3.go", []QueryFunctionOption{QFOName("queryFunction3"), QFOSharedParameters(astutil.Field(ast.NewIdent("int"), ast.NewIdent("arg1"))), QFOScanner(exampleRowScanner), QFOQueryer("q", astutil.MustParseExpr(token.NewFileSet(), "sqlx.Queryer"))}},
		{"example 4 - ellipsis support", ".fixtures/functions-query/output4.go", []QueryFunctionOption{QFOName("queryFunction4"), QFOSharedParameters(astutil.Field(&ast.Ellipsis{Elt: &ast.InterfaceType{Methods: &ast.FieldList{}}}, ast.NewIdent("params"))), QFOScanner(exampleRowScanner), QFOQueryer("q", astutil.MustParseExpr(token.NewFileSet(), "sqlx.Queryer")), QFOQueryerFunction(ast.NewIdent("QueryRow"))}},
		{"example 5 - normalizing parameter names", ".fixtures/functions-query/output5.go", []QueryFunctionOption{QFOName("queryFunction5"), QFOSharedParameters(
			astutil.Field(ast.NewIdent("int"), ast.NewIdent("UUIDArgument")),
			astutil.Field(ast.NewIdent("int"), ast.NewIdent("CamelcaseArgument")),
			astutil.Field(ast.NewIdent("int"), ast.NewIdent("snakecase_argument")),
			astutil.Field(ast.NewIdent("int"), ast.NewIdent("UPPERCASE_ARGUMENT")),
			astutil.Field(ast.NewIdent("int"), ast.NewIdent("lowercase_argument")),
		), QFOScanner(exampleRowScanner), QFOQueryer("q", astutil.MustParseExpr(token.NewFileSet(), "sqlx.Queryer")), QFOQueryerFunction(ast.NewIdent("QueryRow"))}},
		{"example 6 - reserved word in parameters", ".fixtures/functions-query/output11.go", []QueryFunctionOption{QFOName("queryFunction11"), QFOSharedParameters(
			astutil.Field(ast.NewIdent("int"), ast.NewIdent("type")),
			astutil.Field(ast.NewIdent("int"), ast.NewIdent("func")),
		), QFOScanner(exampleRowScanner), QFOQueryer("q", astutil.MustParseExpr(token.NewFileSet(), "sqlx.Queryer")), QFOQueryerFunction(ast.NewIdent("QueryRow"))}},
		{"example 7 - ignored fields on structure", ".fixtures/functions-query/output12.go", []QueryFunctionOption{QFOName("queryFunction12"), QFOSharedParameters(
			astutil.Field(ast.NewIdent("StructA"), ast.NewIdent("arg")),
		), QFOScanner(exampleRowScanner), QFOIgnore("g"), QFOQueryer("q", astutil.MustParseExpr(token.NewFileSet(), "sqlx.Queryer")), QFOQueryerFunction(ast.NewIdent("QueryRow"))}},
	} {
		t.Run(c.name, func(t *testing.T) {
			buffer := bytes.NewBuffer([]byte{})
			formatted := bytes.NewBuffer([]byte{})

			ctx := Context{
				Configuration:  configuration,
				CurrentPackage: pkg,
				FileSet:        token.NewFileSet(),
				Dialect:        dialects.Test{},
				Driver:         driver,
			}
			buffer.WriteString("package example\n\n")
			require.NoError(t, NewQueryFunction(ctx, c.options...).Generate(buffer))
			buffer.WriteString("\n")

			require.NoError(t, astcodec.FormatOutput(formatted, buffer.Bytes()))

			expected, err := os.ReadFile(c.fixture)
			require.NoError(t, err)
			require.Equal(t, string(expected), formatted.String())
		})
	}
}
