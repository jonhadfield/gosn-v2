package cache

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewCacheDBRejectsDirectoryPath(t *testing.T) {
	t.Parallel()

	dir := t.TempDir() + string(os.PathSeparator)
	db, err := NewCacheDB(dir)
	require.Error(t, err)
	require.Nil(t, db)
	require.Contains(t, err.Error(), "file, not a directory")
}

func TestNewCacheDBRejectsExistingFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "existing.db")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))

	db, err := NewCacheDB(path)
	require.Error(t, err)
	require.Nil(t, db)
	require.Contains(t, err.Error(), "already exists")
}

func TestNewAndGetCacheDBRoundTrip(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "fresh.db")
	db, err := NewCacheDB(path)
	require.NoError(t, err)
	require.NotNil(t, db)
	require.NoError(t, db.Close())

	opened, err := GetCacheDB(path)
	require.NoError(t, err)
	require.NotNil(t, opened)
	require.NoError(t, opened.Close())
}

func TestGetCacheDBRejectsMissingAndDirectory(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "missing.db")
	db, err := GetCacheDB(missing)
	require.Error(t, err)
	require.Nil(t, db)
	require.Contains(t, err.Error(), "does not exist")

	db, err = GetCacheDB(t.TempDir())
	require.Error(t, err)
	require.Nil(t, db)
	require.Contains(t, err.Error(), "directory")
}
