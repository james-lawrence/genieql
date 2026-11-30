package generators_test

import (
	"bytes"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/james-lawrence/genieql"
	"github.com/james-lawrence/genieql/astcodec"
	"github.com/james-lawrence/genieql/buildx"
	"github.com/james-lawrence/genieql/dialects"
	"github.com/james-lawrence/genieql/internal/drivers"

	. "github.com/james-lawrence/genieql/generators"

	"github.com/stretchr/testify/require"
)

func scannerFixtures(t *testing.T) (*build.Package, genieql.Configuration, genieql.Driver) {
	pkg := &build.Package{
		Name: "example",
		Dir:  ".fixtures",
		GoFiles: []string{
			"example.go",
		},
	}
	config := genieql.MustConfiguration(
		genieql.NewConfiguration(
			genieql.ConfigurationOptionLocation(
				filepath.Join(".", ".fixtures", genieql.RelDir(), "generators-test.config"),
			),
		),
	)

	driver, err := genieql.LookupDriver(drivers.StandardLib)
	require.NoError(t, err)
	return pkg, config, driver
}

func TestScannerBuiltinTypes(t *testing.T) {
	pkg, config, driver := scannerFixtures(t)

	for _, c := range []struct {
		name, definition, fixture string
	}{
		{"scanner int", `package example; type Int func(arg int)`, ".fixtures/scanners/int.go"},
		{"scanner bool", `package example; type Bool func(arg bool)`, ".fixtures/scanners/bool.go"},
		{"scanner time.Time", `package example; type Time func(arg time.Time)`, ".fixtures/scanners/time.go"},
		{"scanner multipleParams", `package example; type MultipleParam func(arg1, arg2 int, arg3 bool, arg4 string)`, ".fixtures/scanners/multiple_params.go"},
		{"scanner private mode", `package example; type privateInt func(arg int)`, ".fixtures/scanners/private_int.go"},
		{"scanner using structure", `package example; type StructExample func(arg StructA)`, ".fixtures/scanners/struct_example.go"},
	} {
		t.Run(c.name, func(t *testing.T) {
			buffer := bytes.NewBuffer([]byte{})
			formatted := bytes.NewBuffer([]byte{})
			fset := token.NewFileSet()

			node, err := parser.ParseFile(fset, "example", c.definition, 0)
			require.NoError(t, err)

			buffer.WriteString("package example\n\n")
			for _, d := range genieql.SelectFuncType(genieql.FindTypes(node)...) {
				gens := ScannerFromGenDecl(
					d,
					ScannerOptionContext(Context{
						Configuration:  config,
						Build:          buildx.Clone(build.Default),
						CurrentPackage: pkg,
						FileSet:        token.NewFileSet(),
						Dialect:        dialects.Test{},
						Driver:         driver,
					}),
					ScannerOptionEnableMode(ModeStatic),
				)
				for _, g := range gens {
					require.NoError(t, g.Generate(buffer))
					buffer.WriteString("\n")
				}
			}
			expected, err := os.ReadFile(c.fixture)
			require.NoError(t, err)
			require.NoError(t, astcodec.FormatOutput(formatted, buffer.Bytes()))
			require.Equal(t, string(expected), formatted.String())
		})
	}
}

func TestScannerSpecifiedOutputs(t *testing.T) {
	_, config, driver := scannerFixtures(t)

	for _, c := range []struct {
		name, definition, fixture string
		options                   []ScannerOption
	}{
		{"scanner int without interface", `package example; type IntNoInterface func(arg int)`, ".fixtures/scanners/int_without_interface.go", []ScannerOption{ScannerOptionOutputMode(ModeStatic | ModeDynamic)}},
		{"scanner int without static", `package example; type IntNoStatic func(arg int)`, ".fixtures/scanners/int_without_static.go", []ScannerOption{ScannerOptionOutputMode(ModeInterface | ModeDynamic)}},
		{"scanner int without dynamic", `package example; type IntNoDynamic func(arg int)`, ".fixtures/scanners/int_without_dynamic.go", []ScannerOption{ScannerOptionOutputMode(ModeInterface | ModeStatic)}},
	} {
		t.Run(c.name, func(t *testing.T) {
			buffer := bytes.NewBuffer([]byte{})
			formatted := bytes.NewBuffer([]byte{})
			fset := token.NewFileSet()

			node, err := parser.ParseFile(fset, "example", c.definition, 0)
			require.NoError(t, err)
			soc := ScannerOptionContext(Context{
				FileSet:       token.NewFileSet(),
				Build:         buildx.Clone(build.Default),
				Configuration: config,
				Dialect:       dialects.Test{},
				Driver:        driver,
			})

			buffer.WriteString("package example\n\n")
			for _, d := range genieql.SelectFuncType(genieql.FindTypes(node)...) {
				for _, g := range ScannerFromGenDecl(d, append(c.options, soc)...) {
					require.NoError(t, g.Generate(buffer))
					buffer.WriteString("\n")
				}
			}
			expected, err := os.ReadFile(c.fixture)
			require.NoError(t, err)
			require.NoError(t, astcodec.FormatOutput(formatted, buffer.Bytes()))
			require.Equal(t, string(expected), formatted.String())
		})
	}
}
