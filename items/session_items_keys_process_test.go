package items

import (
	"testing"

	"github.com/jonhadfield/gosn-v2/session"
	"github.com/stretchr/testify/require"
)

func TestProcessSessionItemsKeysMergesInsteadOfReplace(t *testing.T) {
	t.Parallel()

	s := &session.Session{
		ItemsKeys: []session.SessionItemsKey{
			{UUID: "existing", ItemsKey: "old-key", UpdatedAtTimestamp: 1},
		},
	}

	incoming := []session.SessionItemsKey{
		{UUID: "new", ItemsKey: "new-key", Default: true, UpdatedAtTimestamp: 5},
	}

	// Simulate the merge + select path used by processSessionItemsKeysInSavedItems
	// after DecryptAndParseItemsKeys returns (avoids needing a live master key).
	s.ItemsKeys = session.MergeSessionItemsKeys(s.ItemsKeys, incoming)
	defaultKey, ok := session.SelectDefaultItemsKey(s.ItemsKeys)
	require.True(t, ok)
	s.DefaultItemsKey = defaultKey

	require.Len(t, s.ItemsKeys, 2)
	require.Equal(t, "new", s.DefaultItemsKey.UUID)
	require.True(t, s.DefaultItemsKey.Default)

	byUUID := map[string]session.SessionItemsKey{}
	for _, k := range s.ItemsKeys {
		byUUID[k.UUID] = k
	}
	require.Equal(t, "old-key", byUUID["existing"].ItemsKey)
	require.Equal(t, "new-key", byUUID["new"].ItemsKey)
}
