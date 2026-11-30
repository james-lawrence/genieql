package transformx_test

import (
	"testing"
	"unicode"

	. "github.com/james-lawrence/genieql/internal/transformx"
	"github.com/serenize/snaker"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
)

func TestWrap(t *testing.T) {
	for _, c := range []struct {
		name, with, in, out string
	}{
		{"example 1", "'", "hello", "'hello'"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, _, err := transform.String(Wrap(c.with), c.in)
			require.NoError(t, err)
			require.Equal(t, c.out, r)
		})
	}
}

func TestFull(t *testing.T) {
	for _, c := range []struct {
		name    string
		with    func(string) string
		in, out string
	}{
		{"example 1", snaker.CamelToSnake, "HelloWorld", "hello_world"},
		{"example 2 - long input", runes.Map(unicode.ToUpper).String, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, _, err := transform.String(Full(c.with), c.in)
			require.NoError(t, err)
			require.Equal(t, c.out, r)
		})
	}
}
