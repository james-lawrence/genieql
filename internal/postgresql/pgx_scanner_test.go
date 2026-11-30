package postgresql_test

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
	"github.com/james-lawrence/genieql/generators"
	"github.com/james-lawrence/genieql/internal/drivers"
	"github.com/james-lawrence/genieql/internal/testx"

	. "github.com/james-lawrence/genieql/internal/postgresql"

	"github.com/stretchr/testify/require"
)

func TestScanner(t *testing.T) {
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

	for _, c := range []struct {
		name, definition, fixture string
		options                   []generators.ScannerOption
	}{
		{"int", `package example; type Int func(arg1 int)`, ".fixtures/scanners/int.go", []generators.ScannerOption{generators.ScannerOptionOutputMode(generators.ModeStatic)}},
		{"bool", `package example; type Bool func(arg1 bool)`, ".fixtures/scanners/bool.go", []generators.ScannerOption{generators.ScannerOptionOutputMode(generators.ModeStatic)}},
		{"json", `package example; type JSON func(arg1 json.RawMessage)`, ".fixtures/scanners/json.go", []generators.ScannerOption{generators.ScannerOptionOutputMode(generators.ModeStatic | generators.ModeInterface)}},
		{"net.IPNet", `package example; type IPNet func(arg1 net.IPNet)`, ".fixtures/scanners/ipnet.go", []generators.ScannerOption{generators.ScannerOptionOutputMode(generators.ModeStatic | generators.ModeInterface)}},
		{"[]net.IPNet", `package example; type IPNetArray func(arg1 []net.IPNet)`, ".fixtures/scanners/ipnet_array.go", []generators.ScannerOption{generators.ScannerOptionOutputMode(generators.ModeStatic | generators.ModeInterface)}},
	} {
		t.Run(c.name, func(t *testing.T) {
			buffer := bytes.NewBuffer([]byte{})
			formatted := bytes.NewBuffer([]byte{})
			fset := token.NewFileSet()

			node, err := parser.ParseFile(fset, "generated", c.definition, 0)
			require.NoError(t, err)

			soc := generators.ScannerOptionContext(generators.Context{
				Configuration:  config,
				FileSet:        token.NewFileSet(),
				Dialect:        NewDialect(DB),
				Driver:         driver,
				CurrentPackage: pkg,
			})

			buffer.WriteString("package generated\n\n")
			for _, d := range genieql.SelectFuncType(genieql.FindTypes(node)...) {
				for _, g := range generators.ScannerFromGenDecl(d, append(c.options, soc)...) {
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
