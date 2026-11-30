package generators_test

import (
	"bytes"
	"go/build"
	"os"
	"path/filepath"
	"testing"

	"github.com/james-lawrence/genieql"

	_ "github.com/jackc/pgx/v5"
	"github.com/james-lawrence/genieql/astcodec"
	_ "github.com/james-lawrence/genieql/internal/drivers"
	"github.com/james-lawrence/genieql/internal/postgresql"
	"github.com/james-lawrence/genieql/internal/testx"

	. "github.com/james-lawrence/genieql/generators"

	"github.com/stretchr/testify/require"
)

func TestStructure(t *testing.T) {
	pkg := &build.Package{
		Name: "example",
		Dir:  ".fixtures",
		GoFiles: []string{
			"example.go",
		},
	}

	config := genieql.MustReadConfiguration(
		genieql.ConfigurationOptionLocation(
			filepath.Join(genieql.ConfigurationDirectory(), "generators-test.config"),
		),
	)

	driver := testx.Must(genieql.LookupDriver(config.Driver))

	for _, c := range []struct {
		name    string
		fixture string
		options []StructOption
	}{
		{"type1 structure", ".fixtures/structures/type1.go", []StructOption{StructOptionTableStrategy("type1"), StructOptionName("MyStruct")}},
		{"type1 structure with configuration", ".fixtures/structures/type1_configuration.go", []StructOption{StructOptionTableStrategy("type1"), StructOptionName("Lowercase"), StructOptionRenameMap(map[string]string{
			"field1": "CustomName",
		}), StructOptionAliasStrategy(genieql.MCOTransformations("lowercase"))}},
	} {
		t.Run(c.name, func(t *testing.T) {
			buffer := bytes.NewBuffer([]byte{})
			formatted := bytes.NewBuffer([]byte{})

			buffer.WriteString("package example\n\n")
			options := append(c.options, StructOptionContext(Context{
				Configuration:  config,
				Dialect:        postgresql.NewDialect(DB),
				CurrentPackage: pkg,
				Driver:         driver,
			}))
			g := NewStructure(options...)
			require.NoError(t, g.Generate(buffer))
			buffer.WriteString("\n")
			expected, err := os.ReadFile(c.fixture)
			require.NoError(t, err)
			require.NoError(t, astcodec.FormatOutput(formatted, buffer.Bytes()))
			require.Equal(t, string(expected), formatted.String())
		})
	}
}
