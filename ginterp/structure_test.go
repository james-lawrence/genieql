package ginterp_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/james-lawrence/genieql/astcodec"
	"github.com/james-lawrence/genieql/genieqltest"
	. "github.com/james-lawrence/genieql/ginterp"
	"github.com/james-lawrence/genieql/internal/membufx"
	"github.com/james-lawrence/genieql/internal/testx"

	"github.com/stretchr/testify/require"
)

func TestStructure(t *testing.T) {
	config := DialectConfig1()
	ctx, err := genieqltest.GeneratorContext(config)
	require.NoError(t, err)

	for _, c := range []struct {
		name string
		in   Structure
		out  io.Reader
	}{
		{
			"example 1 - basic structure",
			func() Structure {
				s := NewStructure(ctx, "StructureExample1", nil)
				s.From(s.Table("struct_a"))
				return s
			}(),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/structures/example.1.go"))),
		},
		{
			"example 2 - ignored fields",
			func() Structure {
				s := NewStructure(ctx, "StructureExample2", nil)
				s.Ignore("b", "e")
				s.From(s.Table("struct_a"))
				return s
			}(),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/structures/example.2.go"))),
		},
		{
			"example 3 - schema-qualified table",
			func() Structure {
				s := NewStructure(ctx, "StructureExample3", nil)
				s.From(s.Table("schema", "struct_a"))
				return s
			}(),
			io.Reader(membufx.NewMemBuffer(testx.Fixture(".fixtures/structures/example.3.go"))),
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
