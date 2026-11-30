package dialects

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDialectRegistryRegisterDialect(t *testing.T) {
	t.Run("should err if the dialect is already registered", func(t *testing.T) {
		dialect := TestFactory{}
		reg := dialectRegistry{}
		require.NoError(t, reg.RegisterDialect("testDialect", dialect))
		require.ErrorIs(t, reg.RegisterDialect("testDialect", dialect), ErrDuplicateDialect)
	})

	t.Run("should register a dialect", func(t *testing.T) {
		dialect := TestFactory{}
		reg := dialectRegistry{}
		require.NoError(t, reg.RegisterDialect("testDialect", dialect))
	})
}

func TestDialectRegistryLookupDialect(t *testing.T) {
	t.Run("should err if the dialect is not registered", func(t *testing.T) {
		reg := dialectRegistry{}
		dialect, err := reg.LookupDialect("testDialect")
		require.Nil(t, dialect)
		require.EqualError(t, err, "dialect (testDialect) is not registered")
	})

	t.Run("should return the dialect if its been registered", func(t *testing.T) {
		dialectName := "testDialect"
		dialect := TestFactory{}
		reg := dialectRegistry{}
		require.NoError(t, reg.RegisterDialect(dialectName, dialect))
		foundDialect, err := reg.LookupDialect(dialectName)
		require.NoError(t, err)
		require.Equal(t, dialect, foundDialect)
	})
}
