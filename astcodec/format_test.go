package astcodec_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/james-lawrence/genieql/astcodec"

	"github.com/stretchr/testify/require"
)

func TestFormatOutput(t *testing.T) {
	t.Run("should format the code", func(t *testing.T) {
		buffer := bytes.NewBuffer([]byte{})
		require.NoError(t, astcodec.FormatOutput(buffer, []byte(unformattedCode)))
		require.Equal(t, formattedCode, buffer.String())
	})

	t.Run("should error when invalid code is provided", func(t *testing.T) {
		buffer := bytes.NewBuffer([]byte{})
		err := errors.Unwrap(astcodec.FormatOutput(buffer, []byte(invalidCode)))
		require.EqualError(t, err, "failed to add required imports: generated.go:2:1: expected 'package', found 'func'")
	})
}

const invalidCode = `
func HelloWorld() {
	fmt.Println("Hello World")
}
`
const unformattedCode = `
package test
import "fmt"

func HelloWorld() {
fmt.Println("Hello World")
}
`

const formattedCode = `package test

import "fmt"

func HelloWorld() {
	fmt.Println("Hello World")
}
`
