//go:build !no_postgres

package postgres

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyPoolConfig_DefaultsAndOverrides(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close() //nolint:errcheck // test cleanup

	applyPoolConfig(db, PoolConfig{})
	assert.Equal(t, defaultMaxOpenConns, db.Stats().MaxOpenConnections)

	applyPoolConfig(db, PoolConfig{
		MaxOpenConns:    20,
		MaxIdleConns:    25,
		ConnMaxLifetime: 5 * time.Minute,
	})
	assert.Equal(t, 20, db.Stats().MaxOpenConnections)
}
