package genieql_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	. "github.com/james-lawrence/genieql"
	"github.com/james-lawrence/genieql/internal/testx"
	"github.com/james-lawrence/genieql/internal/userx"

	"github.com/stretchr/testify/require"
)

func TestConfiguration(t *testing.T) {
	t.Run("ConfigurationFromURI", func(t *testing.T) {
		t.Run("should extract all fields from the URI", func(t *testing.T) {
			uri, err := url.Parse("postgres://soandso:password@localhost:5432/databasename?sslmode=disable")
			require.NoError(t, err)
			config, err := NewConfiguration(
				ConfigurationOptionDriver("github.com/jackc/pgx"),
				ConfigurationOptionDatabase(uri),
				ConfigurationOptionQueryer("sqlx.Queryer"),
			)
			require.NoError(t, err)
			require.Equal(t, "github.com/jackc/pgx", config.Driver)
			require.Equal(t, "postgres", config.Dialect)
			require.Equal(t, "databasename", config.Database)
			require.Equal(t, "localhost", config.Host)
			require.Equal(t, 5432, config.Port)
			require.Equal(t, "soandso", config.Username)
			require.Equal(t, "password", config.Password)
			require.Equal(t, "sqlx.Queryer", config.Queryer)
		})

		t.Run("should properly extract a URI without a password", func(t *testing.T) {
			uri, err := url.Parse("postgres://soandso@localhost:5432/databasename?sslmode=disable")
			require.NoError(t, err)
			config, err := NewConfiguration(
				ConfigurationOptionDriver("github.com/jackc/pgx"),
				ConfigurationOptionDatabase(uri),
			)
			require.NoError(t, err)
			require.Equal(t, "github.com/jackc/pgx", config.Driver)
			require.Equal(t, "postgres", config.Dialect)
			require.Equal(t, "databasename", config.Database)
			require.Equal(t, "localhost", config.Host)
			require.Equal(t, 5432, config.Port)
			require.Equal(t, "soandso", config.Username)
			require.Equal(t, "", config.Password)
		})

		t.Run("should handle missing ports", func(t *testing.T) {
			uri, err := url.Parse("postgres://soandso@localhost/databasename?sslmode=disable")
			require.NoError(t, err)
			config, err := NewConfiguration(
				ConfigurationOptionDriver("github.com/jackc/pgx"),
				ConfigurationOptionDatabase(uri),
			)
			require.NoError(t, err)
			require.Equal(t, "github.com/jackc/pgx", config.Driver)
			require.Equal(t, "postgres", config.Dialect)
			require.Equal(t, "databasename", config.Database)
			require.Equal(t, "localhost", config.Host)
			require.Equal(t, 0, config.Port)
			require.Equal(t, "soandso", config.Username)
			require.Equal(t, "", config.Password)
		})
	})

	t.Run("Write and Read Configuration", func(t *testing.T) {
		tmpdir := t.TempDir()
		uri, err := url.Parse("postgres://soandso:password@localhost:5432/databasename?sslmode=disable")
		require.NoError(t, err)

		t.Run("should be able to write and read a configuration", func(t *testing.T) {
			var (
				readConfig Configuration
			)
			readConfig, err := NewConfiguration(
				ConfigurationOptionDriver("github.com/jackc/pgx"),
				ConfigurationOptionDatabase(uri),
				ConfigurationOptionLocation(filepath.Join(tmpdir, "dummy.config")),
			)
			require.NoError(t, err)
			config, err := NewConfiguration(
				ConfigurationOptionDriver("github.com/jackc/pgx"),
				ConfigurationOptionDatabase(uri),
				ConfigurationOptionLocation(filepath.Join(tmpdir, "dummy.config")),
				ConfigurationOptionZeroDynamic,
			)
			require.NoError(t, err)
			require.NoError(t, WriteConfiguration(config))

			require.NoError(t, ReadConfiguration(&readConfig, ConfigurationOptionZeroDynamic))
			require.Equal(t, config, readConfig)
		})
	})

	t.Run("Bootstrap", func(t *testing.T) {
		var tmpdir string
		var uri *url.URL

		it := func(name string, fn func(t *testing.T)) {
			t.Run(name, func(t *testing.T) {
				tmpdir = testx.TempDir(t)
				uri = testx.Must(url.Parse("postgres://soandso:password@localhost:5432/databasename?sslmode=disable"))
				fn(t)
			})
		}

		it("should write the config to the specified location", func(t *testing.T) {
			path := filepath.Join(tmpdir, "dummy.config")

			err := Bootstrap(
				ConfigurationOptionLocation(path),
				ConfigurationOptionDriver("github.com/jackc/pgx"),
				ConfigurationOptionDatabase(uri),
				ConfigurationOptionRowType("sqlx.Row"),
			)
			require.NoError(t, err)

			raw, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Equal(t, exampleBootstrapConfiguration, string(raw))
		})

		it("should error if we can't write to the directory", func(t *testing.T) {
			// disable this test when running as root temporarily. need to fix ci/cd.
			// essentially this test will not work if root because permissions are ignored.
			if u := userx.CurrentUserOrDefault(userx.Root()); u.Username == "root" {
				return
			}
			require.NoError(t, os.Chmod(tmpdir, 0444))
			path := filepath.Join(tmpdir, "dir", "dummy.config")

			err := Bootstrap(
				ConfigurationOptionLocation(path),
				ConfigurationOptionDriver("github.com/jackc/pgx"),
				ConfigurationOptionDatabase(uri),
			)
			require.EqualError(t, err, fmt.Sprintf("failed to make bootstrap directory: mkdir %s: permission denied", filepath.Dir(path)))
		})

		it("should error if uri is invalid", func(t *testing.T) {
			path := filepath.Join(tmpdir, "dummy.config")
			uri := &url.URL{
				Scheme: "postgresq",
				Host:   "localhost:abc123",
				Path:   "databasename",
			}

			err := Bootstrap(
				ConfigurationOptionLocation(path),
				ConfigurationOptionDriver("github.com/jackc/pgx"),
				ConfigurationOptionDatabase(uri),
			)
			require.EqualError(t, err, "strconv.Atoi: parsing \"abc123\": invalid syntax")
		})
	})
}

const exampleBootstrapConfiguration = `name: dummy.config
dialect: postgres
driver: github.com/jackc/pgx
queryer: '*sql.DB'
rowtype: sqlx.Row
connectionurl: postgres://soandso:password@localhost:5432/databasename?sslmode=disable
host: localhost
port: 5432
database: databasename
username: soandso
password: password
memorylimit: 16384
`
