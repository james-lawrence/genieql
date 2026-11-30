package internal_test

import (
	"go/types"
	"testing"

	"github.com/jackc/pgtype"
	"github.com/stretchr/testify/require"

	. "github.com/james-lawrence/genieql/internal/postgresql/internal"
)

func TestOIDToType(t *testing.T) {
	for _, c := range []struct {
		name string
		oid  int
		typ  string
	}{
		{"handle booleans", pgtype.BoolOID, "pgtype.Bool"},
		{"handle text", pgtype.TextOID, "pgtype.Text"},
		{"handle text array", pgtype.TextArrayOID, "pgtype.TextArray"},
		{"handle varchar", pgtype.VarcharOID, "pgtype.Varchar"},
		{"handle inet", pgtype.InetOID, "pgtype.Inet"},
		{"handle uuid", pgtype.UUIDOID, "pgtype.UUID"},
		{"handle uuid arrays", pgtype.UUIDArrayOID, "pgtype.UUIDArray"},
		{"handle dates", pgtype.DateOID, "pgtype.Date"},
		{"handle timestamps with timezone", pgtype.TimestamptzOID, "pgtype.Timestamptz"},
		{"handle timestamps", pgtype.TimestampOID, "pgtype.Timestamp"},
		{"handle int20", pgtype.Int2OID, "pgtype.Int2"},
		{"handle int40", pgtype.Int4OID, "pgtype.Int4"},
		{"handle int80", pgtype.Int8OID, "pgtype.Int8"},
		{"handle float32", pgtype.Float4OID, "pgtype.Float4"},
		{"handle float64", pgtype.Float8OID, "pgtype.Float8"},
		{"handle numeric", pgtype.NumericOID, "pgtype.Numeric"},
		{"handle byte arrays", pgtype.ByteaOID, "pgtype.Bytea"},
		{"handle name", pgtype.NameOID, "pgtype.Name"},
		{"handle OID", pgtype.OIDOID, "pgtype.OID"},
	} {
		t.Run(c.name, func(t *testing.T) {
			expr := OIDToType(c.oid)
			require.Equal(t, c.typ, types.ExprString(expr), "unknown expression type(%T) for example expected %s", expr, c.typ)
		})
	}
}
