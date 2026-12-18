package items

import (
	"testing"

	"github.com/jonhadfield/gosn-v2/common"
	"github.com/jonhadfield/gosn-v2/session"
	"github.com/stretchr/testify/require"
)

func TestProcessConflictItemsKeyKeepBase(t *testing.T) {
	t.Parallel()

	local := EncryptedItem{
		UUID:        "ik-local",
		ContentType: common.SNItemTypeItemsKey,
		Content:     "004:local",
		EncItemKey:  "004:local-key",
	}
	server := EncryptedItem{
		UUID:        "ik-local",
		ContentType: common.SNItemTypeItemsKey,
		Content:     "004:server",
		EncItemKey:  "004:server-key",
	}

	toSync, keepServer, err := processConflict(SyncInput{
		Session: &session.Session{Debug: false},
	}, ConflictedItem{
		Type:        ConflictTypeSync,
		ServerItem:  server,
		UnsavedItem: local,
	}, map[string]string{})

	require.NoError(t, err)
	require.Empty(t, keepServer)
	require.Len(t, toSync, 1)
	require.Equal(t, "004:local", toSync[0].Content)
}

func TestProcessConflictItemsKeyKeepBaseWithoutUnsaved(t *testing.T) {
	t.Parallel()

	toSync, keepServer, err := processConflict(SyncInput{
		Session: &session.Session{Debug: false},
	}, ConflictedItem{
		Type: ConflictTypeSync,
		ServerItem: EncryptedItem{
			UUID:        "ik-1",
			ContentType: common.SNItemTypeItemsKey,
		},
	}, map[string]string{})

	require.NoError(t, err)
	require.Empty(t, toSync)
	require.Empty(t, keepServer)
}
