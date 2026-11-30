package genieql

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDriver(t *testing.T) {
	t.Run("driverRegistry", func(t *testing.T) {
		t.Run("RegisterDriver", func(t *testing.T) {
			t.Run("should err if the driver is already registered", func(t *testing.T) {
				driver := testDriver{}
				reg := driverRegistry{}
				require.NoError(t, reg.RegisterDriver("testDriver", driver))
				require.ErrorIs(t, reg.RegisterDriver("testDriver", driver), ErrDuplicateDriver)
			})

			t.Run("should register a driver", func(t *testing.T) {
				driver := testDriver{}
				reg := driverRegistry{}
				require.NoError(t, reg.RegisterDriver("testDriver", driver))
			})
		})

		t.Run("LookupDriver", func(t *testing.T) {
			t.Run("should err if the driver is not registered", func(t *testing.T) {
				reg := driverRegistry{}
				driver, err := reg.LookupDriver("testDriver")
				require.Nil(t, driver)
				require.EqualError(t, err, "requested driver is not registered: 'testDriver'")
			})

			t.Run("should return the driver if its been registered", func(t *testing.T) {
				driverName := "testDriver"
				driver := testDriver{}
				reg := driverRegistry{}
				require.NoError(t, reg.RegisterDriver(driverName, driver))
				foundDriver, err := reg.LookupDriver(driverName)
				require.NoError(t, err)
				require.Equal(t, driver, foundDriver)
			})
		})
	})
}

type testDriver struct{}

func (t testDriver) LookupType(s string) (td ColumnDefinition, b error) { return td, b }
func (t testDriver) Exported() (string, map[string]reflect.Value) {
	return "", map[string]reflect.Value{}
}

func (t testDriver) AddColumnDefinitions(supported ...ColumnDefinition) {

}
