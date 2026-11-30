package astcodec_test

import (
	"go/build"
	"testing"

	"github.com/james-lawrence/genieql"
	. "github.com/james-lawrence/genieql/astcodec"
	"github.com/stretchr/testify/require"
)

func TestLocatePackage(t *testing.T) {
	t.Run("find a the specified package", func(t *testing.T) {
		p, err := LocatePackage("go/build", ".", build.Default, genieql.StrictPackageName("build"))
		require.NoError(t, err)
		require.Equal(t, "build", p.Name)

		p, err = LocatePackage("does/not/exist", ".", build.Default, genieql.StrictPackageName("exist"))
		require.Error(t, err)
		require.Nil(t, p)
	})
}
