package genieql_test

import (
	"bytes"
	"go/printer"
	"go/token"
	"testing"

	. "github.com/james-lawrence/genieql"

	"github.com/stretchr/testify/require"
)

func TestQueryLiteral(t *testing.T) {
	t.Run("return a literal const string with the provided name and value", func(t *testing.T) {
		fset := token.NewFileSet()
		dst := bytes.NewBuffer([]byte{})
		decl := QueryLiteral("MyLiteral", "Value")

		require.NoError(t, printer.Fprint(dst, fset, decl))
		require.Equal(t, "const MyLiteral = `Value`", dst.String())
	})
}
