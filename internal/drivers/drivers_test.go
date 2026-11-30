package drivers_test

import (
	"errors"
	"testing"

	"github.com/james-lawrence/genieql"
	. "github.com/james-lawrence/genieql/internal/drivers"
)

func TestDefaultLookupNullableType(t *testing.T) {
	testfn := lookupDefinitionTest(DefaultTypeDefinitions)
	for _, c := range []struct {
		name, typename, expected string
		err                      error
	}{
		{"int", "int", "sql.NullInt64", nil},
		{"int32", "int32", "sql.NullInt32", nil},
		{"int64", "int64", "sql.NullInt64", nil},
		{"float32", "float32", "sql.NullFloat64", nil},
		{"float64", "float64", "sql.NullFloat64", nil},
		{"bool", "bool", "sql.NullBool", nil},
		{"string", "string", "sql.NullString", nil},
		{"time.Time", "time.Time", "sql.NullTime", nil},
		{"*int", "*int", "sql.NullInt64", nil},
		{"*int32", "*int32", "sql.NullInt32", nil},
		{"*int64", "*int64", "sql.NullInt64", nil},
		{"*float32", "*float32", "sql.NullFloat64", nil},
		{"*float64", "*float64", "sql.NullFloat64", nil},
		{"*bool", "*bool", "sql.NullBool", nil},
		{"*string", "*string", "sql.NullString", nil},
		{"*time.Time", "*time.Time", "sql.NullTime", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			testfn(t, c.typename, c.expected, c.err)
		})
	}
}

func TestDriverColumnDefinitions(t *testing.T) {
	exampleDriver := NewDriver(
		"",
		genieql.ColumnDefinition{Type: "string", ColumnType: "sql.NullString", Native: "string"},
		genieql.ColumnDefinition{Type: "*string", ColumnType: "sql.NullString", Native: "*string"},
		genieql.ColumnDefinition{Type: "int", ColumnType: "sql.NullInt64", Native: "int"},
		genieql.ColumnDefinition{Type: "*int", ColumnType: "sql.NullInt64", Native: "*int"},
	)

	testfn := lookupDefinitionTest(exampleDriver.LookupType)
	for _, c := range []struct {
		name, typename, expected string
		err                      error
	}{
		{"handle int", "int", "sql.NullInt64", nil},
		{"handle *int", "*int", "sql.NullInt64", nil},
		{"handle string", "string", "sql.NullString", nil},
		{"handle *string", "*string", "sql.NullString", nil},
		{"not handle bool", "bool", "", errors.New("not found")},
		{"not handle *bool", "*bool", "", errors.New("not found")},
	} {
		t.Run(c.name, func(t *testing.T) {
			testfn(t, c.typename, c.expected, c.err)
		})
	}
}
