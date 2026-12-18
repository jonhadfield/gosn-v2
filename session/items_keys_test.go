package session

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSelectDefaultItemsKey(t *testing.T) {
	t.Parallel()

	sole := SessionItemsKey{UUID: "only", ItemsKey: "k", UpdatedAtTimestamp: 1}
	got, ok := SelectDefaultItemsKey([]SessionItemsKey{sole})
	require.True(t, ok)
	require.Equal(t, "only", got.UUID)

	marked := SessionItemsKey{UUID: "def", ItemsKey: "k", Default: true, UpdatedAtTimestamp: 1}
	newer := SessionItemsKey{UUID: "new", ItemsKey: "k", UpdatedAtTimestamp: 9}
	got, ok = SelectDefaultItemsKey([]SessionItemsKey{newer, marked})
	require.True(t, ok)
	require.Equal(t, "def", got.UUID)

	older := SessionItemsKey{UUID: "old", ItemsKey: "k", UpdatedAtTimestamp: 2}
	got, ok = SelectDefaultItemsKey([]SessionItemsKey{older, newer})
	require.True(t, ok)
	require.Equal(t, "new", got.UUID)

	_, ok = SelectDefaultItemsKey(nil)
	require.False(t, ok)

	defOld := SessionItemsKey{UUID: "def-old", ItemsKey: "k", Default: true, UpdatedAtTimestamp: 2}
	defNew := SessionItemsKey{UUID: "def-new", ItemsKey: "k", Default: true, UpdatedAtTimestamp: 8}
	got, ok = SelectDefaultItemsKey([]SessionItemsKey{defOld, defNew})
	require.True(t, ok)
	require.Equal(t, "def-new", got.UUID)
}

func TestMergeSessionItemsKeys(t *testing.T) {
	t.Parallel()

	existing := []SessionItemsKey{
		{UUID: "a", ItemsKey: "ka", UpdatedAtTimestamp: 1},
		{UUID: "b", ItemsKey: "kb-old", UpdatedAtTimestamp: 2},
	}
	incoming := []SessionItemsKey{
		{UUID: "b", ItemsKey: "kb-new", UpdatedAtTimestamp: 5, Default: true},
		{UUID: "c", ItemsKey: "kc", UpdatedAtTimestamp: 3},
	}

	merged := MergeSessionItemsKeys(existing, incoming)
	byUUID := map[string]SessionItemsKey{}
	for _, k := range merged {
		byUUID[k.UUID] = k
	}

	require.Len(t, byUUID, 3)
	require.Equal(t, "ka", byUUID["a"].ItemsKey)
	require.Equal(t, "kb-new", byUUID["b"].ItemsKey)
	require.True(t, byUUID["b"].Default)
	require.Equal(t, "kc", byUUID["c"].ItemsKey)
}
