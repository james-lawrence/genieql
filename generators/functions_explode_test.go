package generators_test

import (
	"bytes"
	"go/ast"
	"go/build"
	"go/token"
	"os"
	"testing"

	"github.com/james-lawrence/genieql"
	"github.com/james-lawrence/genieql/astcodec"
	"github.com/james-lawrence/genieql/astutil"
	"github.com/james-lawrence/genieql/dialects"
	. "github.com/james-lawrence/genieql/generators"
	"github.com/james-lawrence/genieql/genieqltest"
	"github.com/james-lawrence/genieql/internal/drivers"

	"github.com/stretchr/testify/require"
)

func explodetest(t *testing.T, config genieql.Configuration, driver genieql.Driver, pkg *build.Package, fixture string, param *ast.Field, fields []genieql.ColumnMap, options ...QueryFunctionOption) {
	buffer := bytes.NewBuffer([]byte{})
	formatted := bytes.NewBuffer([]byte{})

	ctx := Context{
		Configuration:  config,
		CurrentPackage: pkg,
		FileSet:        token.NewFileSet(),
		Dialect:        dialects.Test{},
		Driver:         driver,
	}

	buffer.WriteString("package example\n\n")
	require.NoError(t, NewExploderFunction(ctx, param, fields, options...).Generate(buffer))
	buffer.WriteString("\n")

	require.NoError(t, astcodec.FormatOutput(formatted, buffer.Bytes()))

	expected, err := os.ReadFile(fixture)
	require.NoError(t, err)
	// log.Println(formatted.String())
	// log.Println(string(expected))
	require.Equal(t, string(expected), formatted.String())
}

func TestFunctionsExplode(t *testing.T) {
	pkg := &build.Package{
		Name: "example",
		Dir:  ".fixtures",
		GoFiles: []string{
			"example.go",
		},
	}

	config := genieql.MustConfiguration(
		genieql.NewConfiguration(),
	)

	stdlib, err := genieql.LookupDriver(drivers.StandardLib)
	require.NoError(t, err)

	psql, err := genieql.LookupDriver(drivers.PGX)
	require.NoError(t, err)

	for _, c := range []struct {
		name    string
		config  genieql.Configuration
		driver  genieql.Driver
		pkg     *build.Package
		fixture string
		param   *ast.Field
		fields  []genieql.ColumnMap
		options []QueryFunctionOption
	}{
		{"example 1 - stdlib", config, stdlib, pkg, ".fixtures/functions-explode/output.1.go", astutil.Field(ast.NewIdent("Foo"), ast.NewIdent("arg1")), []genieql.ColumnMap{
			genieqltest.NewColumnMap(stdlib, "int", "arg1", "field1"),
			genieqltest.NewColumnMap(stdlib, "int", "arg1", "field2"),
			genieqltest.NewColumnMap(stdlib, "bool", "arg1", "field3"),
		}, []QueryFunctionOption{QFOName("explodeFunction1")}},
		{"example 2 - postgres", config, psql, pkg, ".fixtures/functions-explode/output.2.go", astutil.Field(ast.NewIdent("Foo"), ast.NewIdent("arg1")), []genieql.ColumnMap{
			genieqltest.NewColumnMap(psql, "int", "arg1", "field1"),
			genieqltest.NewColumnMap(psql, "int", "arg1", "field2"),
			genieqltest.NewColumnMap(psql, "bool", "arg1", "field3"),
			genieqltest.NewColumnMap(psql, "time.Time", "arg1", "field4"),
			genieqltest.NewColumnMap(psql, "*time.Time", "arg1", "field5"),
		}, []QueryFunctionOption{QFOName("explodeFunction1")}},
	} {
		t.Run(c.name, func(t *testing.T) {
			explodetest(t, c.config, c.driver, c.pkg, c.fixture, c.param, c.fields, c.options...)
		})
	}
}
