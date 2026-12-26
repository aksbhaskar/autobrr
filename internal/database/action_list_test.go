// SPDX-License-Identifier: GPL-2.0-or-later

package database

import (
	"database/sql"
	"testing"

	"github.com/autobrr/autobrr/internal/database/migrations"

	sq "github.com/Masterminds/squirrel"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestActionRepoListDiscardsRowsOnIterationError(t *testing.T) {
	handler, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	handler.SetMaxOpenConns(1)
	t.Cleanup(func() { require.NoError(t, handler.Close()) })

	schema, err := migrations.SchemaMigrationsSQLite.ReadFile("sqlite/current_schema_sqlite.sql")
	require.NoError(t, err)
	_, err = handler.ExecContext(t.Context(), string(schema))
	require.NoError(t, err)

	// Return a valid action before making SQLite fail on the next row.
	_, err = handler.ExecContext(t.Context(), `
		INSERT INTO action (name, type, enabled) VALUES ('first', 'TEST', 1);
		CREATE TEMP VIEW action AS
			SELECT * FROM main.action
			UNION ALL
			SELECT * FROM main.action WHERE abs(-9223372036854775808);
	`)
	require.NoError(t, err)

	db := &DB{Handler: handler, Driver: DriverSQLite, squirrel: sq.StatementBuilder}
	actions, err := NewActionRepo(zerolog.Nop(), db).List(t.Context())
	require.ErrorContains(t, err, "integer overflow")
	require.Nil(t, actions)
}
