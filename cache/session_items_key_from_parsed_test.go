package cache

import (
	"testing"

	"github.com/jonhadfield/gosn-v2/items"
	"github.com/jonhadfield/gosn-v2/session"
	"github.com/stretchr/testify/require"
)

func TestSessionItemsKeyFromParsedPreservesDefault(t *testing.T) {
	t.Parallel()

	ik := items.ItemsKey{
		UUID:               "ik-1",
		ItemsKey:           "secret",
		Version:            "004",
		Default:            true,
		CreatedAt:          "2020-01-01T00:00:00.000Z",
		UpdatedAt:          "2020-01-02T00:00:00.000Z",
		CreatedAtTimestamp: 1,
		UpdatedAtTimestamp: 2,
		Deleted:            false,
	}

	got := sessionItemsKeyFromParsed(ik)
	require.Equal(t, session.SessionItemsKey{
		UUID:               "ik-1",
		ItemsKey:           "secret",
		Version:            "004",
		Default:            true,
		CreatedAt:          "2020-01-01T00:00:00.000Z",
		UpdatedAt:          "2020-01-02T00:00:00.000Z",
		CreatedAtTimestamp: 1,
		UpdatedAtTimestamp: 2,
		Deleted:            false,
	}, got)
}

func TestProcessCachedItemsKeysSelectionUsesDefaultFlag(t *testing.T) {
	t.Parallel()

	// Mirror processCachedItemsKeys merge+select after decrypt, so we assert the
	// Default flag survives conversion and drives SelectDefaultItemsKey.
	existing := []session.SessionItemsKey{
		{UUID: "older", ItemsKey: "a", UpdatedAtTimestamp: 9},
	}
	incoming := []session.SessionItemsKey{
		sessionItemsKeyFromParsed(items.ItemsKey{
			UUID:               "marked",
			ItemsKey:           "b",
			Default:            true,
			UpdatedAtTimestamp: 1,
		}),
	}

	merged := session.MergeSessionItemsKeys(existing, incoming)
	def, ok := session.SelectDefaultItemsKey(merged)
	require.True(t, ok)
	require.Equal(t, "marked", def.UUID)
	require.True(t, def.Default)
}
