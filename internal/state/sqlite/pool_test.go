package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpen_FileDBSetsSynchronousNormalAndCappedPool(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	st, err := Open(context.Background(), path)
	require.NoError(t, err)
	defer st.Close() //nolint:errcheck // test cleanup

	assert.Contains(t, fileDSN(path), "_pragma=synchronous(NORMAL)")
	var syncMode int
	require.NoError(t, st.db.QueryRowContext(context.Background(), "PRAGMA synchronous").Scan(&syncMode))
	assert.Equal(t, 1, syncMode, "synchronous=NORMAL reports 1")
	assert.Equal(t, 4, st.db.Stats().MaxOpenConnections)
}
